package usecases

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"Hub/internal/entities"
)

type Scheduler struct {
	states     []*entities.DownloadState
	cancels    map[string]context.CancelFunc
	mu         sync.RWMutex
	rootCtx    context.Context
	rootCancel context.CancelFunc
	config     *Setting
	db         DB
	downloader Downloader
	front      Front
}

type DB interface {
	New(ctx context.Context, state entities.DownloadState) error
	Update(ctx context.Context, state entities.DownloadState) error
	Delete(ctx context.Context, stateID string) error
	GetAllActive(ctx context.Context) ([]*entities.DownloadState, error)
}

type Downloader interface {
	Download(ctx context.Context, source string, info entities.DownloadFileInfo, player string, dir string, quality entities.Quality, Meta map[string]string, OnProgress func(progress float64, speed string)) error // источник для выбора метода, ссылка
}

type Front interface {
	EmitState(state entities.DownloadState)
	EmitProgress(progress entities.DownloadProgress)
}

func NewScheduler(
	s *Setting,
	db DB,
	downloader Downloader,
	front Front,
	) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		states:     make([]*entities.DownloadState, 0),
		cancels:    make(map[string]context.CancelFunc),
		rootCtx:    ctx,
		rootCancel: cancel,
		config:     s,
		db:         db,
		downloader: downloader,
		front:      front,
	}
}

func (s *Scheduler) dispatcher() {
	if s.rootCtx.Err() != nil {
		return
	}
	config := s.config.Get()
	limit := 1
	if config.DownloadMode == 0 {
		limit = 3
	}
	if len(s.cancels) >= limit {
		return
	}
	for _, state := range s.states {
		if state.Status == entities.StatusQueued || state.Status == entities.StatusDownloading {
			for i, file := range state.Items {
				if file.Status == entities.StatusQueued {
					s.createDownloadTheard(
						s.rootCtx,
						file.ID,
						state.ID,
						state.Info.Source,
						file.Info,
						state.Info.Player,
						state.Dir,
						state.Info.Quality,
						state.Info.Meta,
					)
					state.Status = entities.StatusDownloading
					file := &state.Items[i]
					file.Status = entities.StatusDownloading
					if len(s.cancels) >= limit {
						return
					}
				}
			}
		}
	}
}

func (s *Scheduler) createDownloadTheard(
	ctx context.Context,
	fileid,
	stateid,
	source string,
	info entities.DownloadFileInfo,
	player,
	dir string,
	quality entities.Quality,
	Meta map[string]string,
) {
	c, cancel := context.WithCancel(ctx)
	s.cancels[fileid] = cancel

	go func() {
		defer cancel()
		var lastEmit time.Time
		onProgress := func(progress float64, speed string) {
			if time.Since(lastEmit) < 250*time.Millisecond {
				return
			}
			lastEmit = time.Now()

			s.front.EmitProgress(entities.DownloadProgress{
				StateID:  stateid,
				FileID:   fileid,
				Progress: progress,
				NewSpeed: speed,
			})
		}
		err := s.downloader.Download(c, source, info, player, dir, quality, Meta, onProgress)
		var file *entities.DownloadFile
		var dstate *entities.DownloadState
		s.mu.Lock()
		delete(s.cancels, fileid)
		for _, state := range s.states {
			if state.ID == stateid {
				dstate = state
				for i := range state.Items {
					if state.Items[i].ID == fileid {
						file = &state.Items[i]
						break
					}
				}
				break
			}
		}
		if dstate == nil || file == nil {
			s.dispatcher()
			s.mu.Unlock()
			return
		}
		if err != nil {
			file.SpeedDownload = ""
			if file.Status == entities.StatusPaused || file.Status == entities.StatusCancelled || errors.Is(err, context.Canceled) {
				slog.Info("Скачивание успешно остановлено или отменено", "источник", dstate.Info.Source, "название", dstate.Info.Title, "файл", file)
			} else if !errors.Is(err, context.Canceled) {
				slog.Error("Ошибка скачивания", "err", err, "источник", dstate.Info.Source, "название", dstate.Info.Title, "файл", file)
				file.Err = err.Error()
				file.Status = entities.StatusFailed
			}
		} else {
			if file.Status != entities.StatusCompleted {
				slog.Info("Скачивание файла успешно завершено", "источник", dstate.Info.Source, "название", dstate.Info.Title, "файл", file)
				file.Progress = 100
				file.SpeedDownload = ""
				dstate.Completed++
				file.Status = entities.StatusCompleted
				if dstate.Completed == dstate.Total {
					dstate.Status = entities.StatusCompleted
					slog.Info("Скачивание успешно завершено", "источник", dstate.Info.Source, "название", dstate.Info.Title)
				}
			}
		}
		var countfail int
		for _, file := range dstate.Items {
			if file.Status == entities.StatusFailed {
				countfail++
			}
		}
		if countfail > 0 {
			if dstate.Completed+countfail == dstate.Total {
				dstate.Status = entities.StatusFailed
			}
		}
		s.dispatcher()
		dstatecopy := *dstate
		dstatecopy.Items = slices.Clone(dstate.Items)
		s.mu.Unlock()
		cDB, cancelDB := context.WithTimeout(s.rootCtx, 3 * time.Second)
		defer cancelDB()
		if dstatecopy.Status == entities.StatusCompleted{
			if err := s.db.Delete(cDB, dstatecopy.ID); err != nil{
				slog.Error("Не удалось обновить базу данных", "err", err, "источник", dstatecopy.Info.Source, "название", dstatecopy.Info.Title)
			}
		}else{
			if err := s.db.Update(cDB, dstatecopy); err != nil {
				slog.Error("Не удалось обновить базу данных", "err", err, "источник", dstatecopy.Info.Source, "название", dstatecopy.Info.Title)
			}
		}
		
		s.front.EmitState(dstatecopy)
	}()
}

func recalcStatus(state *entities.DownloadState) {
	var hasDownloading, hasQueued, hasPaused bool
	for _, f := range state.Items {
		switch f.Status {
		case entities.StatusDownloading:
			hasDownloading = true
		case entities.StatusQueued:
			hasQueued = true
		case entities.StatusPaused:
			hasPaused = true
		}
	}

	switch {
	case hasDownloading:
		state.Status = entities.StatusDownloading
	case hasQueued:
		state.Status = entities.StatusQueued
	case hasPaused:
		state.Status = entities.StatusPaused
	default:
		state.Status = entities.StatusFailed
	}
}

func (s *Scheduler) Start(req entities.DownloadRequest) error {
	if req.Info.Title == "" || req.Info.Source == "" || len(req.Files) == 0 {
		slog.Error("Не удалось начать скачивание")
		return ErrDownloadReq
	}
	var dir string
	config := s.config.Get()
	if req.Info.Dir == "" {
		dir = config.SaveDefault
	} else {
		dir = filepath.Join(config.SaveDefault, entities.StopSymbol.Replace(req.Info.Dir))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		slog.Error("Не удалось обнаружить папку для сохранения", "err", err, "название папки", dir)
		return ErrDownloadDir
	}

	cDB, cancel := context.WithTimeout(s.rootCtx, 3 * time.Second)
	defer cancel()
	state := entities.NewDownloadState(req.Info, req.Files, dir)
	if err := s.db.New(cDB, *state); err != nil {
		slog.Error("Не удалось создать запись", "err", err, "источник", state.Info.Source, "название", state.Info.Title)
		return ErrDownloadReq
	}
	s.mu.Lock()
	s.states = append(s.states, state)
	s.dispatcher()
	statecopy := *state
	statecopy.Items = slices.Clone(state.Items)
	s.mu.Unlock()

	s.front.EmitState(statecopy)
	return nil
}

func (s *Scheduler) Cancel(stateID, fileID string) error {
	var found bool
	var state *entities.DownloadState
	var stateIndex int
	s.mu.Lock()
	for i, s := range s.states {
		if s.ID == stateID {
			stateIndex = i
			state = s
			break
		}
	}
	if state == nil {
		s.mu.Unlock()
		return nil
	}
	if fileID == "" {
		for i, file := range state.Items {
			found = true
			state.Items[i].Status = entities.StatusCancelled
			cancel, ok := s.cancels[file.ID]
			if !ok {
				continue
			}
			cancel()
		}
		s.states = slices.Delete(s.states, stateIndex, stateIndex+1)
		state.Status = entities.StatusCancelled
	} else if fileID != "" {
		cancel, ok := s.cancels[fileID]
		if ok {
			cancel()
		}
		for i, file := range state.Items {
			if file.ID == fileID {
				found = true
				state.Items = slices.Delete(state.Items, i, i+1)
				state.Total--
				if file.Status == entities.StatusCompleted {
					state.Completed--
				}
				break
			}
		}
		if state.Total <= 0 {
			s.states = slices.Delete(s.states, stateIndex, stateIndex+1)
			state.Status = entities.StatusCancelled
		} else if state.Completed == state.Total {
			s.states = slices.Delete(s.states, stateIndex, stateIndex+1)
			state.Status = entities.StatusCompleted
		} else {
			recalcStatus(state)
		}
	}
	if !found {
		s.mu.Unlock()
		return nil
	}
	statecopy := *state
	statecopy.Items = slices.Clone(state.Items)
	s.mu.Unlock()
	cDB, cancel := context.WithTimeout(s.rootCtx, 3 * time.Second)
	defer cancel()
	switch statecopy.Status {
	case entities.StatusCancelled:
		if err := s.db.Delete(cDB, stateID); err != nil {
			slog.Error("Не удалось удалить запись", "err", err, "источник", statecopy.Info.Source, "название", statecopy.Info.Title)
		}
	case entities.StatusCompleted:
		if err := s.db.Delete(cDB, stateID); err != nil {
			slog.Error("Не удалось удалить запись", "err", err, "источник", statecopy.Info.Source, "название", statecopy.Info.Title)
		}
	default:
		if err := s.db.Update(cDB, statecopy); err != nil {
			slog.Error("Не удалось обновить запись", "err", err, "источник", statecopy.Info.Source, "название", statecopy.Info.Title)
		}
	}
	s.front.EmitState(statecopy)
	return nil
}

func (s *Scheduler) Stop(stateID, fileID string) error { // пауза
	var state *entities.DownloadState
	var changed bool
	s.mu.Lock()
	for _, s := range s.states {
		if s.ID == stateID {
			state = s
			break
		}
	}
	if state == nil {
		s.mu.Unlock()
		return nil
	}
	if fileID == "" {
		for i, file := range state.Items {
			if file.Status == entities.StatusDownloading || file.Status == entities.StatusQueued {
				changed = true
				state.Items[i].Status = entities.StatusPaused
				state.Items[i].SpeedDownload = ""
				cancel, ok := s.cancels[file.ID]
				if !ok {
					continue
				}
				cancel()
			}
		}
	} else if fileID != "" {
		cancel, ok := s.cancels[fileID]
		if ok {
			cancel()
		}
		for i, file := range state.Items {
			if file.ID == fileID {
				if file.Status == entities.StatusDownloading || file.Status == entities.StatusQueued {
					state.Items[i].Status = entities.StatusPaused
					state.Items[i].SpeedDownload = ""
					changed = true
				}
				break
			}
		}
	}
	if !changed {
		s.mu.Unlock()
		return nil
	}
	recalcStatus(state)
	statecopy := *state
	statecopy.Items = slices.Clone(state.Items)
	s.mu.Unlock()
	cDB, cancel := context.WithTimeout(s.rootCtx, 3 * time.Second)
	defer cancel()
	if err := s.db.Update(cDB, statecopy); err != nil {
		slog.Error("Не удалось обновить запись", "err", err, "источник", statecopy.Info.Source, "название", statecopy.Info.Title)
	}
	s.front.EmitState(statecopy)
	return nil
}

func (s *Scheduler) Resume(stateID, fileID string) error {
	var state *entities.DownloadState
	var changed bool
	s.mu.Lock()
	for _, s := range s.states {
		if s.ID == stateID {
			state = s
			break
		}
	}
	if state == nil {
		s.mu.Unlock()
		return nil
	}
	if fileID == "" {
		for i, file := range state.Items {
			if file.Status == entities.StatusFailed || file.Status == entities.StatusPaused {
				state.Items[i].Status = entities.StatusQueued
				state.Items[i].Err = ""
				changed = true
			}
		}
	} else if fileID != "" {
		for i, file := range state.Items {
			if file.ID == fileID {
				if file.Status == entities.StatusFailed || file.Status == entities.StatusPaused {
					state.Items[i].Status = entities.StatusQueued
					state.Items[i].Err = ""
					changed = true
				}
				break
			}
		}
	}
	if !changed {
		s.mu.Unlock()
		return nil
	}
	recalcStatus(state)
	s.dispatcher()
	statecopy := *state
	statecopy.Items = slices.Clone(state.Items)
	s.mu.Unlock()
	cDB, cancel := context.WithTimeout(s.rootCtx, 3 * time.Second)
	defer cancel()
	if err := s.db.Update(cDB, statecopy); err != nil {
		slog.Error("Не удалось обновить запись", "err", err, "источник", statecopy.Info.Source, "название", statecopy.Info.Title)
	}
	s.front.EmitState(statecopy)
	return nil
}

func (s *Scheduler) Restore() error {
	mode := s.config.Get().AutoResumeDownloadMode
	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()
	safelyStates, err := s.db.GetAllActive(ctx)
	if err != nil {
		return err
	}
	if len(safelyStates) == 0{
		return nil
	}

	switch mode {
	case 1:
		for _, state := range safelyStates {
			changed := false
			for i, file := range state.Items {
				if file.Status == entities.StatusDownloading {
					changed = true
					state.Items[i].SpeedDownload = ""
					state.Items[i].Status = entities.StatusQueued
				}
			}
			if changed {
				recalcStatus(state)
				cDB, cancel := context.WithTimeout(s.rootCtx, 3 * time.Second)
				defer cancel()
				if err := s.db.Update(cDB, *state); err != nil {
					slog.Error("Не удалось обновить запись", "err", err, "источник", state.Info.Source, "название", state.Info.Title)
				}
			}
		}
	default:
		for _, state := range safelyStates {
			changed := false
			for i, file := range state.Items {
				if file.Status == entities.StatusDownloading || file.Status == entities.StatusQueued {
					changed = true
					state.Items[i].SpeedDownload = ""
					state.Items[i].Status = entities.StatusPaused

				}
			}
			if changed {
				recalcStatus(state)
				cDB, cancel := context.WithTimeout(s.rootCtx, 3 * time.Second)
				defer cancel()
				if err := s.db.Update(cDB, *state); err != nil {
					slog.Error("Не удалось обновить запись", "err", err, "источник", state.Info.Source, "название", state.Info.Title)
				}
			}
		}
	}
	s.mu.Lock()
	s.states = safelyStates
	s.dispatcher()
	s.mu.Unlock()
	return nil
}

func (s *Scheduler) Get() []entities.DownloadState {
	s.mu.Lock()
	defer s.mu.Unlock()
	getState := make([]entities.DownloadState, 0, len(s.states))
	for _, state := range s.states {
		stcopy := *state
		stcopy.Items = slices.Clone(stcopy.Items)
		getState = append(getState, stcopy)
	}

	return getState
}

func (s *Scheduler) Shutdown() {
	s.rootCancel()
}

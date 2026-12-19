package usecases

import (
	"fmt"
	"log/slog"
	"sync"

	"Hub/internal/entities"
)

type Setting struct {
	actualConfig entities.Config
	json         CfgGateways
	fileExplorer OSfileExplorer
	Mutex        sync.RWMutex
	updateLog	UpdateLog
}

type CfgGateways interface {
	Read() (entities.Config, error)
	Write(cfg entities.Config) error
}

type UpdateLog interface{
	SetEnabled(enabled bool)error
}

type OSfileExplorer interface{
	OpenDialog(string) (string, error)
}


func (s * Setting)checkData(cfg entities.Config) error {
	if cfg.SaveDefault == ""{
		return ErrSaveDefault
	}
	if cfg.DefaultQuality < entities.Q720p {
		return ErrQualitySetting
	}

	return nil
}

func NewSetting(cfgGateways CfgGateways, l UpdateLog, f OSfileExplorer) *Setting {
	cfg, err := cfgGateways.Read()
	if err != nil {
		slog.Warn("Ошибка чтения конфига настроек", "err", err)
		cfg = entities.NewDefaultConfig()
	}
	return &Setting{
		actualConfig: cfg,
		json:         cfgGateways,
		fileExplorer: f,
		Mutex:        sync.RWMutex{},
		updateLog: l,
	}
}

func (s *Setting) Get() entities.Config{
	s.Mutex.RLock()
	defer s.Mutex.RUnlock()
	return s.actualConfig
}

func (s *Setting) Update(cfg entities.Config) error {
	if err := s.checkData(cfg); err != nil {
		slog.Error("Применение пользовательских настроек", "err", err)
		return err
	}
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	if err := s.json.Write(cfg); err != nil {
		slog.Error("Применение пользовательских настроек", "err", err)
		return ErrUpdateSetting
	}
	if cfg.WriteLog != s.actualConfig.WriteLog{
		if err := s.updateLog.SetEnabled(cfg.WriteLog); err != nil{
			return err
		}
	}
	s.actualConfig = cfg
	slog.Info("Успешное обновление настроек")
	return nil
}

func (s *Setting) Reset() error {
	d := entities.NewDefaultConfig()
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	if err := s.json.Write(d); err != nil {
		slog.Error("Сброс настроек", "err", err)
		return ErrResetSetting
	}
	s.actualConfig = d
	slog.Info("Успешный сброс настроек")
	return nil
}

func (s *Setting) OpenExpWindow()(string, error){
	s.Mutex.RLock()
	c := s.actualConfig.SaveDefault
	s.Mutex.RUnlock()
	path, err := s.fileExplorer.OpenDialog(c)
	if err != nil{
		slog.Error("Открытие окна выбора папки", "err", err)
		return "", fmt.Errorf("Не удалось изменить папку для сохранения по причине: %w", err)
	}
	slog.Info("Успешный запуск окна выбора папки")
	return path, nil
}
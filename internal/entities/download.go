package entities

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"uuid"
)

var StopSymbol = strings.NewReplacer(
	":", "",
	"?", "",
	"*", "",
	`"`, "",
	"|", "",
	"<", "",
	">", "",
)

type DownloadStatus int

const (
	StatusQueued DownloadStatus = iota
	StatusCompleted
	StatusFailed
	StatusDownloading
	StatusPaused
	StatusCancelled
)

type DownloadFileInfo struct {
	FileName string `json:"filename"`
	Url      string `json:"url"`
}

type DownloadInfo struct {
	Title   string            `json:"title"`
	Source  string            `json:"source"`
	Player  string            `json:"player"`
	Quality Quality           `json:"quality"`
	Dir     string            `json:"titledir"`
	Meta    map[string]string `json:"meta"`
}

type DownloadRequest struct {
	Info  DownloadInfo       `json:"info"`
	Files []DownloadFileInfo `json:"files"`
}

type DownloadFile struct {
	ID            string           `json:"id"`
	Info          DownloadFileInfo `json:"info"`
	Status        DownloadStatus   `json:"status"`
	Progress      float64          `json:"progress"`
	SpeedDownload string           `json:"speed"`
	Err           string           `json:"err"`
}

type DownloadState struct {
	ID        string         `json:"id"`
	Info      DownloadInfo   `json:"info"`
	Status    DownloadStatus `json:"status"`
	Total     int            `json:"total"`
	Completed int            `json:"completed"`
	Items     []DownloadFile `json:"items"`
	Dir       string         `json:"dir"`
	Created   time.Time      `json:"time"`
}

type DownloadProgress struct {
	StateID  string  `json:"stateid"`
	FileID   string  `json:"fileid"`
	Progress float64 `json:"progress"`
	NewSpeed string  `json:"speed"`
}

func newDownloadFiles(files []DownloadFileInfo, stateID string) []DownloadFile {
	items := make([]DownloadFile, 0, len(files))

	for i, file := range files {
		newfile := DownloadFile{
			ID:     stateID + "_" + strconv.Itoa(i),
			Info:   file,
			Status: StatusQueued,
		}
		items = append(items, newfile)
	}

	return items
}

func NewDownloadState(info DownloadInfo, files []DownloadFileInfo, dir string) *DownloadState {
	id := uuid.New().String()

	items := newDownloadFiles(files, id)

	return &DownloadState{
		ID:        id,
		Info:      info,
		Status:    StatusQueued,
		Total:     len(items),
		Completed: 0,
		Items:     items,
		Dir:       dir,
		Created:   time.Now(),
	}
}


func NewDownloadStateForDB(id, dir, i string, status, total, completed int, created int64)(*DownloadState, error){
	var info DownloadInfo
	if err := json.Unmarshal([]byte(i), &info); err != nil{
		return nil, err
	}

	return &DownloadState{
		ID: id,
		Info: info,
		Status: DownloadStatus(status),
		Total: total,
		Completed: completed,
		Items: make([]DownloadFile, total),
		Dir: dir,
		Created: time.UnixMilli(created),
	}, nil

}

func NewDonloadfileForBD(id, i, speed, err string, status int, progress float64)(DownloadFile, error){
	var info DownloadFileInfo
	if err := json.Unmarshal([]byte(i), &info); err != nil{

	}
	return DownloadFile{
			ID:     id,
			Info:   info,
			Status: DownloadStatus(status),
		}, nil
}
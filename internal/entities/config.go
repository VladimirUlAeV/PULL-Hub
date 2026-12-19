package entities

import (
	"os"
	"github.com/adrg/xdg"
)

type Theme int
var (
	Default Theme = 0
	New Theme = 1
)

type DMode int
var(
	MultiStream DMode = 0 //три потока
	SingleStream DMode = 1
)
func (d DMode)String() string{
	switch d{
	case MultiStream:
		return "Мультипоточное"
	case SingleStream: 
		return "Последовательно"
	default:
		return ""
	}
} 

type ARDM int
var(
	SafelyMode ARDM = 0
	AutoRestart ARDM = 1
)

type Config struct{
	DownloadMode DMode `json:"downloadmode"` //режим скачивания файлов
	SaveDefault string `json:"saveDefault"` //папка для сохранения данных
	DefaultQuality Quality `json:"defaultQuality"` //Приоритет по качеству
	Theme Theme`json:"theme"`
	AutoResumeDownloadMode ARDM `json:"autoResumeDownloadMode"`

	WriteLog bool	`json:"log"` //Запись логов
}
func NewDefaultConfig()Config{
	dir := xdg.UserDirs.Download
	if _, err := os.Stat(dir); err != nil{
		dir = "" //пользователь сам выберет папку
	}

	return Config{
		DownloadMode: 1,
		SaveDefault: dir,
		DefaultQuality: 1,
		Theme: 0,
		AutoResumeDownloadMode: 0,

		WriteLog: false,
	}
}
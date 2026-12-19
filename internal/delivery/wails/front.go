package wails

import (
	"Hub/internal/entities"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	EventDownloadState    = "download:state"
	EventDownloadProgress = "download:progress"
)

type Front struct {
	app *application.App
}

func NewFront() *Front {
	return &Front{}
}

func (f *Front) EmitState(state entities.DownloadState) {
	f.app = application.Get()
	f.app.Event.Emit(EventDownloadState, state)
}

func (f *Front) EmitProgress(p entities.DownloadProgress) {
	f.app = application.Get()
	f.app.Event.Emit(EventDownloadProgress, p)
}
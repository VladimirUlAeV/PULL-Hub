package explorer

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Explorer struct{}

func NewExplorer() *Explorer {
	return &Explorer{}
}

// OpenDialog Функция для открытия окна, которое предоставляет выбор папки
func (e *Explorer) OpenDialog(actual string) (string, error) {
	app := application.Get()
	dialog := app.Dialog.OpenFile().
		SetTitle("Выберите папку для сохранения").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true)

	if win := app.Window.Current(); win != nil {
		dialog.AttachToWindow(win)
	}

	if actual != "" {
		if info, err := os.Stat(actual); err == nil && info.IsDir() {
			dialog.SetDirectory(filepath.Clean(actual))
		}
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(err.Error(), "cancel") {
			return "", nil
		}
		return "", err
	}
	return path, nil
}


package pkg

import (
	"log/slog"
	"os"
)

func NewLogger(file *os.File) *slog.Logger {
	setingsHandler := slog.HandlerOptions{}
	setingsHandler.Level = slog.LevelDebug
	setingsHandler.AddSource = true
	handler := slog.NewTextHandler(file, &setingsHandler) //(файл для логов, структура с настройками хэндлера)
	return slog.New(handler)
}

func CreateNewLogFile() (*os.File, error) {
	fileRoute := "app.log"

	file, err := os.OpenFile(fileRoute, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return file, nil
}

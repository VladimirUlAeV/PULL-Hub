package pkg

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

type LogFileActions struct {
	mu   sync.Mutex
	file *os.File
}

func NewLogFileActions() (*LogFileActions, error) {
	f, err := NewLogFile()
	if err != nil {
		return nil, err
	}

	return &LogFileActions{
		file: f,
	}, nil
}

func NewLogger(file io.Writer) *slog.Logger {
	settingsHandler := slog.HandlerOptions{}
	settingsHandler.Level = slog.LevelDebug
	settingsHandler.AddSource = true
	handler := slog.NewTextHandler(file, &settingsHandler) //(файл для логов, структура с настройками хэндлера)
	return slog.New(handler)
}

func NewLogFile() (*os.File, error) {
	p, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("Ошибка создания лог файла: %w", err)
	}

	fileRoute := filepath.Join(p, "PULL Hub", "app.log")

	if err := os.MkdirAll(filepath.Dir(fileRoute), 0o755); err != nil {
		return nil, err
	}

	file, err := os.OpenFile(fileRoute, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (l *LogFileActions) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		return l.file.Write(p)
	}

	return len(p), nil
}

func (l *LogFileActions) SetEnabled(enabled bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch enabled {
	case true:
		if l.file == nil {
			file, err := NewLogFile()
			if err != nil {
				return err
			}
			l.file = file
		}
	default:
		if l.file != nil {
			if err := l.file.Close(); err != nil {
				l.file = nil
				return err
			}
			l.file = nil
		}
	}
	return nil
}

func (l *LogFileActions) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		if err := l.file.Close(); err != nil {
			l.file = nil
			return err
		}
		l.file = nil
		return nil
	}
	return nil
}

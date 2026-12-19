package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"Hub/internal/entities"
)

type Config struct {
	path string
}

func NewConfig() (*Config, error) {
	p, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("Ошибка создания конфиг файла: %w", err)
	}

	return &Config{
		path: filepath.Join(p, "PULL Hub", "config.json"),
	}, nil
}

// Read функция нужна для чтения из конфиг файл, мьютексы должны соблюдаться на стороне вызова
func (c *Config) Read() (entities.Config, error) {
	cfg := entities.NewDefaultConfig()
	body, err := os.ReadFile(c.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			c.Write(cfg)
			return cfg, err
		}
		return cfg, err
	}

	if err := json.Unmarshal(body, &cfg); err != nil {
		return entities.NewDefaultConfig(), err
	}

	return cfg, nil
}

// Write функция нужна для записи в конфиг файл, мьютексы должны соблюдаться на стороне вызова
func (c *Config) Write(cfg entities.Config) error {
	pathDir := filepath.Dir(c.path)
	if err := os.MkdirAll(pathDir, 0o755); err != nil {
		return fmt.Errorf("Ошибка преобразования пользовательских настроик: %w", err)
	}
	body, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("Ошибка преобразования пользовательских настроик: %w", err)
	}
	tpmP := c.path + ".tmp"
	if err := os.WriteFile(tpmP, body, 0o644); err != nil {
		return fmt.Errorf("Ошибка преобразования пользовательских настроик: %w", err)
	}

	if err := os.Rename(tpmP, c.path); err != nil {
		os.Remove(tpmP)
		return fmt.Errorf("Ошибка преобразования пользовательских настроик: %w", err)
	}
	return nil
}
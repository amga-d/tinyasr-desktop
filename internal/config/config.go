// Package config хранит настройки в ~/Library/Application Support/voice-tray.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// DefaultKey — keycode правого ⌘.
const DefaultKey = 54

type Config struct {
	Key  uint16 `json:"key"`
	Lang string `json:"lang"`
}

// Dir возвращает папку данных приложения.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "voice-tray"), nil
}

func Load(dir string) (Config, error) {
	c := Config{Key: DefaultKey, Lang: "ru"}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}

func Save(dir string, c Config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "config.json"), b, 0o600)
}

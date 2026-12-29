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

// Режимы работы.
const (
	ModeNormal  = "normal"  // волна, вставка после отпускания
	ModePreview = "preview" // черновые слова в поп-овере, вставка после отпускания
	ModeWords   = "words"   // черновик печатается в поле и исправляется на ходу
)

type Config struct {
	Key  uint16 `json:"key"`
	Lang string `json:"lang"`
	Mode string `json:"mode"`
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
	c := Config{Key: DefaultKey, Lang: "ru", Mode: ModeNormal}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(b, &c)
	if c.Mode != ModePreview && c.Mode != ModeWords {
		c.Mode = ModeNormal
	}
	return c, err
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

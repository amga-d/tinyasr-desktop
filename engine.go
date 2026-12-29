package main

import (
	"errors"
	"os"
	"path/filepath"
)

// engineDir — папка с tasr-bin и models внутри приложения.
func engineDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	// Команда tinyasr — ссылка, ресурсы ищем рядом с настоящим бинарником.
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return "", err
	}
	dir := filepath.Join(filepath.Dir(exe), "..", "Resources")
	if _, err := os.Stat(filepath.Join(dir, "tasr-bin")); err != nil {
		return "", errors.New("the speech engine is missing from the app, rebuild it: ./engine/build.sh && mygo build")
	}
	return dir, nil
}

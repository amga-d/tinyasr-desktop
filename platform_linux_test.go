package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Дополнение ставится, не трогая остальные, и убирается.
func TestExtensionCommand(t *testing.T) {
	if _, err := exec.LookPath("gsettings"); err != nil || exec.Command("gsettings", "get", "org.gnome.shell", "enabled-extensions").Run() != nil {
		t.Skip("нужны настройки GNOME")
	}
	// Своя папка настроек: настоящие не меняются.
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("GSETTINGS_BACKEND", "keyfile")
	enabled := func() string {
		out, err := exec.Command("gsettings", "get", "org.gnome.shell", "enabled-extensions").Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	if err := exec.Command("gsettings", "set", "org.gnome.shell", "enabled-extensions", "['other@x']").Run(); err != nil {
		t.Fatal(err)
	}
	for range 2 { // второй раз — обновление
		if err := extensionCommand([]string{"install"}, &strings.Builder{}); err != nil {
			t.Fatal(err)
		}
	}
	if got := enabled(); got != "['other@x', '"+extensionID+"']" {
		t.Errorf("включены %s", got)
	}
	dir, _ := extensionDir()
	if _, err := os.Stat(filepath.Join(dir, "extension.js")); err != nil {
		t.Error(err)
	}
	if err := extensionCommand([]string{"remove"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if got := enabled(); got != "['other@x']" {
		t.Errorf("включены %s", got)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("папка осталась: %v", err)
	}
}

func TestTriggerLabel(t *testing.T) {
	for in, want := range map[string]string{
		"Press <Control><Alt>space": "Ctrl+Alt+Space",
		"Press <Alt><Super>space":   "Super+Alt+Space",
		"Нажмите <Super>d":          "Super+D",
		"Press F9":                  "F9",
		"Ctrl+Alt+Space":            "Ctrl+Alt+Space", // KDE
		"":                          "not set",
	} {
		if got := triggerLabel(in); got != want {
			t.Errorf("triggerLabel(%q) = %q, ждали %q", in, got, want)
		}
	}
}

func TestUseXWayland(t *testing.T) {
	for _, c := range []struct {
		name   string
		env    map[string]string
		layers bool
		want   bool
	}{
		{"GNOME", map[string]string{"WAYLAND_DISPLAY": "w", "DISPLAY": ":0", "XDG_CURRENT_DESKTOP": "ubuntu:GNOME"}, true, true},
		{"KDE со слоями", map[string]string{"WAYLAND_DISPLAY": "w", "DISPLAY": ":0", "XDG_CURRENT_DESKTOP": "KDE"}, true, false},
		{"KDE без слоёв", map[string]string{"WAYLAND_DISPLAY": "w", "DISPLAY": ":0", "XDG_CURRENT_DESKTOP": "KDE"}, false, true},
		{"без XWayland", map[string]string{"WAYLAND_DISPLAY": "w", "XDG_CURRENT_DESKTOP": "GNOME"}, false, false},
		{"X11", map[string]string{"DISPLAY": ":0"}, false, false},
		{"выбор пользователя", map[string]string{"GDK_BACKEND": "wayland", "WAYLAND_DISPLAY": "w", "DISPLAY": ":0"}, false, false},
	} {
		if got := useXWayland(func(k string) string { return c.env[k] }, func() bool { return c.layers }); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

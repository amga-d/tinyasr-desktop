package paste

import (
	"context"
	"slices"
	"testing"

	"tinyasr-desktop/internal/portal/portaltest"
)

// setup подменяет буфер обмена и активное приложение.
func setup(t *testing.T, clip, app string) (*portaltest.Portal, *[]string) {
	t.Helper()
	p := portaltest.New(t)
	Init(t.TempDir())
	written := &[]string{}
	readClipboard = func() string { return clip }
	writeClipboard = func(s string) error { *written = append(*written, s); return nil }
	currentApp = func() string { return app }
	t.Cleanup(func() { readClipboard, writeClipboard, currentApp = systemRead, systemWrite, activeApp })
	return p, written
}

var (
	ctrlV      = []portaltest.Key{{Sym: keysymControl, State: 1}, {Sym: keysymV, State: 1}, {Sym: keysymV}, {Sym: keysymControl}}
	ctrlShiftV = []portaltest.Key{{Sym: keysymControl, State: 1}, {Sym: keysymShift, State: 1}, {Sym: keysymShiftV, State: 1},
		{Sym: keysymShiftV}, {Sym: keysymShift}, {Sym: keysymControl}}
)

func TestKeys(t *testing.T) {
	for _, c := range []struct {
		name, keys, app string
		want            []portaltest.Key
	}{
		{"обычное приложение", KeysAuto, "Firefox", ctrlV},
		{"терминал", KeysAuto, "ptyxis", ctrlShiftV},
		{"приложение неизвестно", KeysAuto, "", ctrlV},
		{"всегда Ctrl+V", KeysPlain, "ptyxis", ctrlV},
		{"всегда Ctrl+Shift+V", KeysShift, "Firefox", ctrlShiftV},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, written := setup(t, "старое", c.app)
			if err := Text("привет", c.keys); err != nil {
				t.Fatal(err)
			}
			p.Do(func() {
				if !slices.Equal(p.Keys, c.want) {
					t.Errorf("клавиши %v, ждали %v", p.Keys, c.want)
				}
				if len(p.Closed) != 1 {
					t.Errorf("сеанс ввода не закрыт: %v", p.Closed)
				}
			})
			if !slices.Equal(*written, []string{"привет", "старое"}) {
				t.Errorf("буфер: %q", *written)
			}
		})
	}
}

// Разрешение спрашивают один раз: дальше каждый сеанс предъявляет токен прошлого.
func TestPermissionIsRemembered(t *testing.T) {
	p, _ := setup(t, "", "")
	for range 2 { // второй раз спрашивать нечего
		if err := Prepare(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := Text("x", KeysPlain); err != nil {
			t.Fatal(err)
		}
	}
	p.Do(func() {
		if want := []string{"", "token-1", "token-2"}; !slices.Equal(p.Tokens, want) {
			t.Errorf("токены %q, ждали %q", p.Tokens, want)
		}
	})
}

// Редактор стирает только разошедшийся хвост и вставляет только новое.
func TestEditor(t *testing.T) {
	p, written := setup(t, "старое", "Firefox")
	e, err := Edit(KeysAuto)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"привет мир", "привет мир", "привет, мир"} {
		if err := e.Set(text); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	backspace := []portaltest.Key{{Sym: keysymBackspace, State: 1}, {Sym: keysymBackspace}}
	want := slices.Concat(ctrlV, slices.Repeat(backspace, 4), ctrlV)
	p.Do(func() {
		if !slices.Equal(p.Keys, want) {
			t.Errorf("клавиши %v, ждали %v", p.Keys, want)
		}
		if len(p.Closed) != 1 {
			t.Errorf("сеанс ввода не закрыт: %v", p.Closed)
		}
	})
	if !slices.Equal(*written, []string{"привет мир", ", мир", "старое"}) {
		t.Errorf("буфер: %q", *written)
	}
}

// В чужом окне ничего не стираем и не вставляем.
func TestEditorStopsInAnotherApp(t *testing.T) {
	p, _ := setup(t, "", "Firefox")
	e, err := Edit(KeysAuto)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.Set("раз"); err != nil {
		t.Fatal(err)
	}
	currentApp = func() string { return "ptyxis" }
	if err := e.Set("два"); err != ErrMoved {
		t.Errorf("получили %v", err)
	}
	p.Do(func() {
		if !slices.Equal(p.Keys, ctrlV) {
			t.Errorf("лишние клавиши: %v", p.Keys)
		}
	})
}

func TestDeniedKeepsText(t *testing.T) {
	p, written := setup(t, "старое", "")
	p.Do(func() { p.Deny = true })
	if err := Text("привет", KeysPlain); err == nil {
		t.Fatal("нужна ошибка")
	}
	if !slices.Equal(*written, []string{"привет"}) {
		t.Errorf("текст должен остаться в буфере: %q", *written)
	}
}

func TestIsTerminal(t *testing.T) {
	for app, want := range map[string]bool{
		"ptyxis": true, "org.gnome.Ptyxis": true, "gnome-terminal-server": true, "/usr/bin/kitty": true, "Konsole": true,
		"Firefox": false, "org.gnome.TextEditor": false, "": false, "footnotes": false,
	} {
		if got := isTerminal(app); got != want {
			t.Errorf("isTerminal(%q) = %v", app, got)
		}
	}
}

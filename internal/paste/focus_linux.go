package paste

import (
	"context"
	"path"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// Терминалы вставляют по Ctrl+Shift+V: Ctrl+V в них — управляющий символ.
var terminals = []string{
	"alacritty", "blackbox", "console", "cosmic-term", "foot", "ghostty", "gnome-terminal", "gnome-terminal-server",
	"guake", "kgx", "kitty", "konsole", "lxterminal", "mate-terminal", "ptyxis", "qterminal", "rio", "terminator",
	"tilix", "terminology", "warp", "wezterm", "wezterm-gui", "xfce4-terminal", "yakuake",
}

func isTerminal(app string) bool {
	// Имя бывает и идентификатором: org.gnome.Ptyxis.
	app = strings.ToLower(path.Base(app))
	short := app[strings.LastIndexByte(app, '.')+1:]
	for _, t := range terminals {
		if app == t || short == t {
			return true
		}
	}
	return false
}

const (
	a11yRoot    = dbus.ObjectPath("/org/a11y/atspi/accessible/root")
	accessible  = "org.a11y.atspi.Accessible"
	stateActive = 1 // ATSPI_STATE_ACTIVE
)

type ref struct {
	Bus  string
	Path dbus.ObjectPath
}

// activeApp — имя приложения с активным окном, если оно доступно через AT-SPI.
func activeApp() string {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	session, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		return ""
	}
	defer session.Close()
	var addr string
	if session.Object("org.a11y.Bus", "/org/a11y/bus").CallWithContext(ctx, "org.a11y.Bus.GetAddress", 0).Store(&addr) != nil {
		return ""
	}
	bus, err := dbus.Connect(addr, dbus.WithContext(ctx))
	if err != nil {
		return ""
	}
	defer bus.Close()

	children := func(r ref) (list []ref) {
		_ = bus.Object(r.Bus, r.Path).CallWithContext(ctx, accessible+".GetChildren", 0).Store(&list)
		return list
	}
	apps := children(ref{"org.a11y.atspi.Registry", a11yRoot})
	found := make(chan string, len(apps))
	// Параллельно: зависшее приложение не должно задерживать остальные.
	for _, app := range apps {
		go func() {
			for _, win := range children(app) {
				var state []uint32
				_ = bus.Object(win.Bus, win.Path).CallWithContext(ctx, accessible+".GetState", 0).Store(&state)
				if len(state) == 0 || state[0]&(1<<stateActive) == 0 {
					continue
				}
				if v, err := bus.Object(app.Bus, app.Path).GetProperty(accessible + ".Name"); err == nil {
					// Сама оболочка GNOME считает себя активной всегда.
					if name, _ := v.Value().(string); name != "" && name != "gnome-shell" {
						found <- name
						return
					}
				}
			}
			found <- ""
		}()
	}
	for range apps {
		select {
		case name := <-found:
			if name != "" {
				return name
			}
		case <-ctx.Done():
			return ""
		}
	}
	return ""
}

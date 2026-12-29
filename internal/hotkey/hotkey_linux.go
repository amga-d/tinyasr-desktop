package hotkey

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"tinyasr-desktop/internal/i18n"
	"tinyasr-desktop/internal/portal"
)

const (
	shortcutID = "record"
	// DefaultTrigger предлагается системе, окончательно клавиши выбирает пользователь.
	DefaultTrigger = "CTRL+ALT+space"
)

// Listener через портал GlobalShortcuts сообщает о нажатиях в канал Events.
// Клавиши назначает и хранит сама система, поэтому кодов здесь нет.
type Listener struct {
	Events chan Event
	// OnTrigger получает сочетание так, как его называет система. Пустая
	// строка — клавиши не назначены. Вызывается из другой горутины.
	OnTrigger func(string)

	mu      sync.Mutex
	conn    *portal.Conn
	session dbus.ObjectPath
	held    bool
	retry   time.Duration
}

// New: коды клавиш бывают только на macOS.
func New([]uint16) *Listener {
	return &Listener{Events: make(chan Event, 16), OnTrigger: func(string) {}, retry: time.Second}
}

// Start просит систему назначить сочетание и следит за ним. Первый раз система
// спрашивает пользователя, поэтому вызов может длиться долго.
func (l *Listener) Start() error {
	signals, err := l.bind()
	if err != nil {
		return err
	}
	go l.watch(signals)
	return nil
}

func (l *Listener) bind() (<-chan *dbus.Signal, error) {
	c, err := portal.Open()
	if err != nil {
		return nil, err
	}
	if c.Version(portal.GlobalShortcuts) == 0 {
		c.Close()
		return nil, fmt.Errorf("%s", i18n.T(
			"рабочий стол не поддерживает глобальные клавиши (нужен GNOME 48+ или KDE Plasma 6)",
			"this desktop has no global shortcuts (GNOME 48+ or KDE Plasma 6 is needed)"))
	}
	signals, err := c.Signals(portal.GlobalShortcuts)
	if err != nil {
		c.Close()
		return nil, err
	}
	ctx := context.Background()
	session, err := c.Session(ctx, portal.GlobalShortcuts)
	if err != nil {
		c.Close()
		return nil, err
	}
	type shortcut struct {
		ID    string
		Props portal.Options
	}
	res, err := c.Request(ctx, portal.GlobalShortcuts+".BindShortcuts", nil, session, []shortcut{{shortcutID, portal.Options{
		"description":       dbus.MakeVariant(i18n.T("Держать во время диктовки", "Hold to dictate")),
		"preferred_trigger": dbus.MakeVariant(DefaultTrigger),
	}}}, "")
	if err != nil {
		c.Close()
		return nil, err
	}
	l.mu.Lock()
	l.conn, l.session = c, session
	l.mu.Unlock()
	trigger, _ := triggerOf(res["shortcuts"])
	l.OnTrigger(trigger)
	return signals, nil
}

// triggerOf достаёт из a(sa{sv}) название нашего сочетания.
func triggerOf(list dbus.Variant) (trigger string, ok bool) {
	var shortcuts []struct {
		ID    string
		Props portal.Options
	}
	if list.Value() == nil || dbus.Store([]any{list.Value()}, &shortcuts) != nil {
		return "", false
	}
	for _, s := range shortcuts {
		if s.ID == shortcutID {
			trigger, _ = s.Props["trigger_description"].Value().(string)
			return trigger, true
		}
	}
	return "", false
}

func (l *Listener) watch(signals <-chan *dbus.Signal) {
	for {
		for s := range signals {
			if portal.Gone(s, l.session) {
				break
			}
			l.handle(s)
		}
		// Отпускания уже не будет: запись не должна идти вечно.
		if l.held {
			l.held = false
			l.send(Event{Kind: Cancel})
		}
		l.conn.Close()
		for {
			time.Sleep(l.retry)
			next, err := l.bind()
			if err == nil {
				signals = next
				break
			}
			log.Print("глобальные клавиши: ", err)
			l.retry = min(2*l.retry, time.Minute)
		}
	}
}

func (l *Listener) handle(s *dbus.Signal) {
	if len(s.Body) < 2 || s.Body[0] != l.session {
		return
	}
	switch s.Name {
	case portal.GlobalShortcuts + ".Activated":
		// Пока клавишу держат, она может повторяться.
		if s.Body[1] == shortcutID && !l.held {
			l.held = true
			l.send(Event{Kind: Down})
		}
	case portal.GlobalShortcuts + ".Deactivated":
		if s.Body[1] == shortcutID && l.held {
			l.held = false
			l.send(Event{Kind: Up})
		}
	case portal.GlobalShortcuts + ".ShortcutsChanged":
		if trigger, ok := triggerOf(dbus.MakeVariant(s.Body[1])); ok {
			l.OnTrigger(trigger)
		}
	}
}

// send ждёт место в канале: потерянное отпускание оставило бы запись включённой.
func (l *Listener) send(e Event) { l.Events <- e }

// Configure открывает системные настройки, где меняется сочетание.
func (l *Listener) Configure() error {
	l.mu.Lock()
	c, session := l.conn, l.session
	l.mu.Unlock()
	if c != nil && c.Version(portal.GlobalShortcuts) >= 2 {
		if err := c.Call(context.Background(), portal.GlobalShortcuts+".ConfigureShortcuts", session, "", portal.Options{}); err == nil {
			return nil
		}
	}
	for _, args := range [][]string{
		{"gnome-control-center", "applications", portal.AppID},
		{"systemsettings", "kcm_keys"},
	} {
		if path, err := exec.LookPath(args[0]); err == nil {
			cmd := exec.Command(path, args[1:]...)
			if err := cmd.Start(); err != nil {
				return err
			}
			go func() { _ = cmd.Wait() }()
			return nil
		}
	}
	return fmt.Errorf("%s", i18n.T("открой настройки клавиатуры системы", "open the keyboard settings of your system"))
}

package hotkey

import (
	"errors"
	"testing"
	"time"

	"tinyasr-desktop/internal/portal"
	"tinyasr-desktop/internal/portal/portaltest"
)

func started(t *testing.T) (*portaltest.Portal, *Listener, chan string) {
	t.Helper()
	p := portaltest.New(t)
	l := New(nil)
	triggers := make(chan string, 8)
	l.OnTrigger = func(s string) { triggers <- s }
	l.retry = 20 * time.Millisecond
	if err := l.Start(); err != nil {
		t.Fatal(err)
	}
	return p, l, triggers
}

func expect[T comparable](t *testing.T, ch <-chan T, want T) {
	t.Helper()
	select {
	case got := <-ch:
		if got != want {
			t.Fatalf("получили %v, ждали %v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("не дождались %v", want)
	}
}

func kinds(l *Listener) <-chan Kind {
	ch := make(chan Kind, 16)
	go func() {
		for e := range l.Events {
			ch <- e.Kind
		}
	}()
	return ch
}

func TestHoldAndRelease(t *testing.T) {
	p, l, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	p.Do(func() {
		if p.AppID != portal.AppID || len(p.Bound) != 1 || p.Bound[0].Props["preferred_trigger"].Value() != DefaultTrigger {
			t.Errorf("портал получил %q, %v", p.AppID, p.Bound)
		}
	})
	events := kinds(l)
	p.Emit("Activated", "other") // чужое сочетание
	p.Emit("Activated", shortcutID)
	p.Emit("Activated", shortcutID) // автоповтор
	p.Emit("Deactivated", shortcutID)
	p.Emit("Deactivated", shortcutID)
	p.Emit("Activated", shortcutID)
	for _, want := range []Kind{Down, Up, Down} {
		expect(t, events, want)
	}
}

func TestTriggerChanged(t *testing.T) {
	p, _, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	p.Rebind("Press F9")
	expect(t, triggers, "Press F9")
}

// Портал перезапустился посреди записи: её надо бросить, а клавиши вернуть.
func TestPortalRestart(t *testing.T) {
	p, l, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	events := kinds(l)
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
	p.Stop()
	expect(t, events, Cancel)
	p.Serve()
	expect(t, triggers, "Press <Control><Alt>space")
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
}

func TestDenied(t *testing.T) {
	p := portaltest.New(t)
	p.Do(func() { p.Deny = true })
	if err := New(nil).Start(); !errors.Is(err, portal.ErrDenied) {
		t.Fatalf("получили %v", err)
	}
}

func TestNoPortal(t *testing.T) {
	p := portaltest.New(t)
	p.Stop()
	if err := New(nil).Start(); err == nil {
		t.Fatal("без портала нужна ошибка")
	}
}

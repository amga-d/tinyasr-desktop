// Package portal разговаривает с XDG Desktop Portal: через него приложения
// в Wayland получают глобальные клавиши и ввод в чужие окна.
package portal

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
)

const (
	busName = "org.freedesktop.portal.Desktop"
	objPath = dbus.ObjectPath("/org/freedesktop/portal/desktop")

	GlobalShortcuts = "org.freedesktop.portal.GlobalShortcuts"
	RemoteDesktop   = "org.freedesktop.portal.RemoteDesktop"

	requestIface = "org.freedesktop.portal.Request"
	sessionIface = "org.freedesktop.portal.Session"
)

// AppID — имя desktop-файла, под которым портал помнит разрешения.
const AppID = "tinyasr-desktop"

// ErrDenied — пользователь закрыл или отклонил запрос системы.
var ErrDenied = errors.New("the request was declined")

var tokens atomic.Uint64

// Options — параметры вызова портала.
type Options = map[string]dbus.Variant

// Conn — отдельное соединение с шиной: портал связывает разрешения с ним.
type Conn struct{ bus *dbus.Conn }

// Open подключается к порталу и представляется ему.
func Open() (*Conn, error) {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	c := &Conn{bus}
	// Представиться можно только до первого обращения. Старые порталы этого
	// интерфейса не знают и определяют приложение сами, поэтому без ошибки.
	bus.Object(busName, objPath).Call("org.freedesktop.host.portal.Registry.Register", 0, AppID, Options{})
	return c, nil
}

func (c *Conn) Close() { _ = c.bus.Close() }

// Version — версия интерфейса портала, 0 если его нет.
func (c *Conn) Version(iface string) uint32 {
	v, err := c.bus.Object(busName, objPath).GetProperty(iface + ".version")
	if err != nil {
		return 0
	}
	n, _ := v.Value().(uint32)
	return n
}

// Call вызывает метод, который отвечает сразу.
func (c *Conn) Call(ctx context.Context, method string, args ...any) error {
	return c.bus.Object(busName, objPath).CallWithContext(ctx, method, 0, args...).Err
}

func token() string { return fmt.Sprintf("tinyasr%d", tokens.Add(1)) }

// Request вызывает метод, ответ на который приходит сигналом: он может ждать
// решения пользователя. opts становится последним аргументом.
func (c *Conn) Request(ctx context.Context, method string, opts Options, args ...any) (Options, error) {
	tok := token()
	if opts == nil {
		opts = Options{}
	}
	opts["handle_token"] = dbus.MakeVariant(tok)
	// Путь ответа известен заранее: подписываемся до вызова, чтобы не опоздать.
	sender := strings.ReplaceAll(strings.TrimPrefix(c.bus.Names()[0], ":"), ".", "_")
	path := dbus.ObjectPath(fmt.Sprintf("%s/request/%s/%s", objPath, sender, tok))
	match := []dbus.MatchOption{dbus.WithMatchObjectPath(path), dbus.WithMatchInterface(requestIface), dbus.WithMatchMember("Response")}
	if err := c.bus.AddMatchSignal(match...); err != nil {
		return nil, err
	}
	defer func() { _ = c.bus.RemoveMatchSignal(match...) }()
	signals := make(chan *dbus.Signal, 32)
	c.bus.Signal(signals)
	defer c.bus.RemoveSignal(signals)

	if err := c.Call(ctx, method, append(args, opts)...); err != nil {
		return nil, err
	}
	for {
		select {
		case <-ctx.Done():
			c.bus.Object(busName, path).Go(requestIface+".Close", dbus.FlagNoReplyExpected, nil)
			return nil, ctx.Err()
		case s, ok := <-signals:
			if !ok {
				return nil, dbus.ErrClosed
			}
			if s.Path != path || s.Name != requestIface+".Response" {
				continue
			}
			var code uint32
			var results Options
			if err := dbus.Store(s.Body, &code, &results); err != nil {
				return nil, err
			}
			switch code {
			case 0:
				return results, nil
			case 1:
				return nil, fmt.Errorf("%s: %w", method, ErrDenied)
			}
			return nil, fmt.Errorf("%s: the desktop portal failed", method)
		}
	}
}

// Session создаёт сеанс интерфейса iface.
func (c *Conn) Session(ctx context.Context, iface string) (dbus.ObjectPath, error) {
	res, err := c.Request(ctx, iface+".CreateSession", Options{"session_handle_token": dbus.MakeVariant(token())})
	if err != nil {
		return "", err
	}
	// По спецификации это путь, но порталы отдают строку.
	switch h := res["session_handle"].Value().(type) {
	case string:
		return dbus.ObjectPath(h), nil
	case dbus.ObjectPath:
		return h, nil
	}
	return "", errors.New("the desktop portal returned no session")
}

// CloseSession завершает сеанс.
func (c *Conn) CloseSession(session dbus.ObjectPath) {
	_ = c.bus.Object(busName, session).Call(sessionIface+".Close", 0).Err
}

// Signals подписывается на сигналы интерфейса и на закрытие сеансов.
// Канал закрывается вместе с соединением.
func (c *Conn) Signals(iface string) (<-chan *dbus.Signal, error) {
	for _, i := range []string{iface, sessionIface} {
		if err := c.bus.AddMatchSignal(dbus.WithMatchInterface(i)); err != nil {
			return nil, err
		}
	}
	// Портал мог перезапуститься: сеансы при этом исчезают без сигнала.
	if err := c.bus.AddMatchSignal(dbus.WithMatchInterface("org.freedesktop.DBus"),
		dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, busName)); err != nil {
		return nil, err
	}
	ch := make(chan *dbus.Signal, 64)
	c.bus.Signal(ch)
	return ch, nil
}

// Gone сообщает, что сеанса больше нет.
func Gone(s *dbus.Signal, session dbus.ObjectPath) bool {
	switch s.Name {
	case sessionIface + ".Closed":
		return s.Path == session
	case "org.freedesktop.DBus.NameOwnerChanged":
		return len(s.Body) > 0 && s.Body[0] == busName
	}
	return false
}

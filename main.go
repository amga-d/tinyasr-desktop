// voice-tray: держишь клавишу — идёт запись, отпустил — текст вставлен.
package main

import (
	"context"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"

	"voice-tray/internal/config"
	"voice-tray/internal/hotkey"
)

const iconIdle = "🎙"

type app struct {
	dir   string
	cfg   config.Config
	keys  *hotkey.Listener
	langs chan string
	modes chan string
	tray  *mygo.Tray
	over  *overlay

	soundStart, soundStop string

	statusItem, keyItem *mygo.MenuItem
	menu                *mygo.Menu
}

func main() {
	dir, err := config.Dir()
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		log.Print("config.json не прочитан, беру настройки по умолчанию: ", err)
	}
	a := &app{dir: dir, cfg: cfg, keys: hotkey.New(cfg.Key), langs: make(chan string, 1), modes: make(chan string, 1)}

	if a.soundStart, err = writeSound(dir, "start.wav", startWAV); err != nil {
		log.Print(err)
	}
	if a.soundStop, err = writeSound(dir, "stop.wav", stopWAV); err != nil {
		log.Print(err)
	}

	mygo.App.OnReady(func() {
		mygo.App.Dock.Hide()
		if err := a.buildTray(); err != nil {
			log.Fatal(err)
		}
		a.over = newOverlay()
		go a.listen()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// listen просит разрешения и ждёт, пока пользователь выдаст доступ к клавиатуре.
func (a *app) listen() {
	ctx := context.Background()
	for _, p := range []permissionflow.Permission{permissionflow.Microphone, permissionflow.Accessibility} {
		if permissionflow.Allowed(p) {
			continue
		}
		if _, err := permissionflow.Request(ctx, p); err != nil {
			log.Print(err)
		}
	}
	for !permissionflow.Allowed(permissionflow.Accessibility) {
		a.status("⚠️", "Выдай доступ Accessibility в настройках")
		time.Sleep(2 * time.Second)
	}
	if err := a.keys.Start(); err != nil {
		a.fail(err)
		return
	}
	a.status(iconIdle, "Готов")
	a.run()
}

func (a *app) buildTray() error {
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "voice-tray", Title: iconIdle})
	if err != nil {
		return err
	}
	a.tray = tray
	a.statusItem = &mygo.MenuItem{Label: "Запуск…", Disabled: true}
	a.keyItem = &mygo.MenuItem{
		Label: keyLabel(a.cfg.Key),
		Click: func(*mygo.MenuItem, *mygo.Window) {
			a.keys.Capture()
			a.keyItem.Label = "Нажми новую клавишу (Esc — отмена)"
			a.status("⌨️", "Жду клавишу")
		},
	}
	var langs []*mygo.MenuItem
	for _, l := range []struct{ code, label string }{{"ru", "Русский"}, {"en", "English"}, {"uk", "Українська"}} {
		langs = append(langs, &mygo.MenuItem{
			Label:   l.label,
			Type:    mygo.MenuItemRadio,
			Checked: a.cfg.Lang == l.code,
			Click:   func(*mygo.MenuItem, *mygo.Window) { go func() { a.langs <- l.code }() },
		})
	}
	var modes []*mygo.MenuItem
	for _, m := range []struct{ code, label string }{
		{config.ModeNormal, "Обычный"},
		{config.ModePreview, "Живой поп-овер"},
		{config.ModeWords, "Печатать по словам"},
	} {
		modes = append(modes, &mygo.MenuItem{
			Label:   m.label,
			Type:    mygo.MenuItemRadio,
			Checked: a.cfg.Mode == m.code,
			Click:   func(*mygo.MenuItem, *mygo.Window) { go func() { a.modes <- m.code }() },
		})
	}
	a.menu = mygo.NewMenu([]*mygo.MenuItem{
		a.statusItem,
		{Type: mygo.MenuItemSeparator},
		a.keyItem,
		{Label: "Язык", Submenu: langs},
		{Label: "Режим", Submenu: modes},
		{Type: mygo.MenuItemSeparator},
		{Label: "Выход", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	tray.SetMenu(a.menu)
	return nil
}

func keyLabel(code uint16) string {
	return "Клавиша: " + hotkey.Name(code) + " (изменить…)"
}

func (a *app) status(icon, text string) {
	mygo.RunOnMain(func() {
		a.tray.SetTitle(icon)
		a.statusItem.Label = text
		a.tray.SetMenu(a.menu)
	})
}

func (a *app) showKey(code uint16) {
	mygo.RunOnMain(func() { a.keyItem.Label = keyLabel(code) })
	a.status(iconIdle, "Готов")
}

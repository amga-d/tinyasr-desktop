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

type app struct {
	dir   string
	cfg   config.Config
	keys  *hotkey.Listener
	langs chan string
	modes chan string
	tray  *mygo.Tray
	over  *overlay

	soundStart, soundStop string

	panel *panel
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
	a := &app{dir: dir, cfg: cfg, keys: hotkey.New(cfg.Keys), langs: make(chan string, 1), modes: make(chan string, 1), panel: newPanel(cfg)}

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
		a.status(stateWarning, "Выдай доступ Accessibility в настройках")
		time.Sleep(2 * time.Second)
	}
	if err := a.keys.Start(); err != nil {
		a.fail(err)
		return
	}
	a.status(stateIdle, "")
	a.run()
}

func (a *app) buildTray() error {
	icon, template := iconPNG(stateIdle)
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "voice-tray", Icon: icon, IconIsTemplate: template})
	if err != nil {
		return err
	}
	a.tray = tray
	tray.SetAccessibilityLabel("Voice Tray")
	tray.OnClick(a.togglePanel)
	return nil
}

// status красит значок и пишет в панели, что не так.
func (a *app) status(state trayState, message string) {
	icon, template := iconPNG(state)
	mygo.RunOnMain(func() {
		if err := a.tray.SetIcon(icon, template); err != nil {
			log.Print(err)
		}
		a.panel.message.Set(message)
	})
}

// tinyasr-desktop: держишь клавишу — идёт запись, отпустил — текст вставлен.
package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"

	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/hotkey"
	"tinyasr-desktop/internal/i18n"
	"tinyasr-desktop/internal/models"
)

type app struct {
	engine string // папка с движком внутри приложения
	dir    string
	cfg    config.Config
	keys   *hotkey.Listener
	langs  chan string
	modes  chan string
	tray   *mygo.Tray
	over   *overlay

	soundStart, soundStop string

	panel *panel
}

func main() {
	// С аргументами это CLI, без них — приложение в трее. -psn_… добавляет сам macOS.
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-psn") {
		os.Exit(runCLI(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	// «tinyasr» без аргументов — это справка, а не запуск трея: иначе агент зависнет.
	if filepath.Base(os.Args[0]) == command {
		os.Exit(runCLI([]string{"help"}, os.Stdin, os.Stdout, os.Stderr))
	}
	dir, err := config.Dir()
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		log.Print("config.json не прочитан, беру настройки по умолчанию: ", err)
	}
	cfg.Lang = models.AvailableOrEnglish(dir, cfg.Lang)
	engine, err := engineDir()
	if err != nil {
		log.Fatal(err)
	}
	a := &app{engine: engine, dir: dir, cfg: cfg, keys: hotkey.New(cfg.Keys), langs: make(chan string, 1), modes: make(chan string, 1), panel: newPanel(cfg)}

	// Звуки записываются при каждом запуске: нет файла, значит запуск первый.
	_, err = os.Stat(filepath.Join(dir, "start.wav"))
	firstRun := errors.Is(err, fs.ErrNotExist)

	if a.soundStart, err = writeSound(dir, "start.wav", startWAV); err != nil {
		log.Print(err)
	}
	if a.soundStop, err = writeSound(dir, "stop.wav", stopWAV); err != nil {
		log.Print(err)
	}

	mygo.App.OnReady(func() {
		mygo.App.Dock.Hide()
		if langs := mygo.App.PreferredLanguages(); len(langs) > 0 {
			i18n.Russian = strings.HasPrefix(langs[0], "ru")
		}
		a.panel.message.Set(i18n.T("Запуск…", "Starting…"))
		if err := a.buildTray(); err != nil {
			log.Fatal(err)
		}
		a.over = newOverlay()
		linkCommand()
		// Окон у приложения нет: без этого обновлённую версию сочтут неудачной.
		mygo.Updater.ConfirmStart()
		go autoUpdate(func(v string) {
			mygo.RunOnMain(func() { a.panel.update.Set(v) })
		})
		go a.listen()
		// Клик по приложению, которое уже запущено: без этого ничего не видно.
		mygo.App.OnActivate(func(bool) { a.showPanel() })
		if firstRun {
			// Значку в строке меню нужно мгновение, чтобы встать на место.
			time.AfterFunc(time.Second, func() { mygo.RunOnMain(a.showPanel) })
		}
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
		a.status(stateWarning, i18n.T("Выдай доступ Accessibility в настройках", "Allow Accessibility access in Settings"))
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
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "tinyasr-desktop", Icon: icon, IconIsTemplate: template})
	if err != nil {
		return err
	}
	a.tray = tray
	tray.SetAccessibilityLabel("TinyASR Desktop")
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

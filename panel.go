package main

import (
	"bytes"
	"image/color"
	"image/png"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/hotkey"
	"tinyasr-desktop/internal/i18n"
)

const (
	panelW    = 320
	panelH    = 250 // начальная, дальше окно подгоняется под содержимое
	lastRunes = 30  // сколько букв последней диктовки показывать
	repoURL   = "https://github.com/rmay1er/tinyasr-desktop"
)

var (
	modeCodes = []string{config.ModeNormal, config.ModePreview, config.ModeWords}
	langCodes = []string{"ru", "en", "uk"}
	langNames = map[string]string{"ru": "Русский", "en": "English", "uk": "Українська"}

	trayIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M2 7.5v3M5.5 5v8M9 2.5v13M12.5 5.5v7M16 7.5v3"/></svg>`))
	powerIcon = lineIcon(`<path d="M9 2.5v6M5.3 4.8a6 6 0 1 0 7.4 0"/>`)
	downIcon  = lineIcon(`<path d="M5 7l4 4 4-4"/>`)
	copyIcon  = lineIcon(`<rect x="6.5" y="6.5" width="8.5" height="8.5" rx="2"/><path d="M11.5 4.5v-.5a1.5 1.5 0 0 0-1.5-1.5H4A1.5 1.5 0 0 0 2.5 4v6A1.5 1.5 0 0 0 4 11.5h.5"/>`)
)

// githubIcon — mark-github из Octicons (MIT).
var githubIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor"><path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z"/></svg>`))

func lineIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

// menuIcon — значок строки меню: волна и под ней «asr».
var menuIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 18" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path stroke-width="1.5" d="M3 4.5v2M7 2.5v6M11 1v9M15 3v5M19 4.5v2"/><path stroke-width="1.1" d="M7.7 13.62C6.3 11.82 4.5 13.18 4.5 14.75S6.3 17.68 7.7 15.88M7.9 12.5v4.5M12.7 13.04C10.7 11.82 9.1 14.07 11.2 14.75S11.7 17.68 9.7 16.46M14.5 12.5v4.5M14.5 14.53C15.1 12.5 16.5 12.28 17.5 12.95"/></svg>`))

// trayState — то, что показывает значок.
type trayState int

const (
	stateIdle trayState = iota
	stateRecording
	stateWarning
)

// iconPNG рисует значок. Обычный — шаблон: macOS сама красит его под строку меню.
func iconPNG(state trayState) (data []byte, template bool) {
	var c color.Color = color.Black
	switch state {
	case stateRecording:
		c = color.NRGBA{R: 255, G: 69, B: 58, A: 255}
	case stateWarning:
		c = color.NRGBA{R: 255, G: 159, B: 10, A: 255}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, menuIcon.Image(44, 36, c)) // в буфер PNG пишется без ошибок
	return b.Bytes(), state == stateIdle
}

// panel — окно под значком. Сигналы меняются только на главном потоке.
type panel struct {
	win *mygo.Window

	message   *ui.Signal[string] // пусто, когда всё в порядке
	keys      *ui.Signal[[]uint16]
	capturing *ui.Signal[bool]
	mode      *ui.Signal[int]
	lang      *ui.Signal[string]
	last      *ui.Signal[string]

	update   *ui.Signal[string] // версия, которая скачана и ждёт перезапуска
	captured time.Time          // когда закончилось назначение клавиши
}

func newPanel(cfg config.Config) *panel {
	mode := 0
	for i, code := range modeCodes {
		if code == cfg.Mode {
			mode = i
		}
	}
	return &panel{
		message:   ui.NewSignal(""),
		keys:      ui.NewSignalFunc(cfg.Keys, slices.Equal),
		capturing: ui.NewSignal(false),
		mode:      ui.NewSignal(mode),
		lang:      ui.NewSignal(cfg.Lang),
		last:      ui.NewSignal(""),
		update:    ui.NewSignal(""),
	}
}

// keyCaptured вызывается на главном потоке, когда клавиша назначена или отменена.
func (p *panel) keyCaptured(codes []uint16) {
	p.keys.Set(codes)
	p.capturing.Set(false)
	p.captured = time.Now()
}

func (a *app) togglePanel() {
	p := a.panel
	if p.win != nil {
		p.win.Close()
		return
	}
	p.win = mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:       a.tray,
		Placement:  mygo.PlacementBottom,
		Gap:        4,
		Width:      panelW,
		Height:     panelH,
		FitContent: true,
		Focusable:  true,
		Shadow:     true,
		Popover:    true,
		Content:    ui.View(a.panelView),
	})
	p.win.OnClosed(func() {
		p.win = nil
		// Иначе следующий нажатый модификатор молча стал бы клавишей записи.
		if p.capturing.Peek() {
			p.capturing.Set(false)
			a.keys.CancelCapture()
		}
	})
}

var (
	box     = s.Of(s.Width(panelW), s.Padding(12), s.Gap(10))
	row     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10))
	card    = s.Of(s.Padding(4), s.Radius(10), s.Background(s.RGBA(127, 127, 127, 0.12)))
	setting = s.Of(row, s.Padding(5))
	grow    = s.Grow(1)
	label   = s.Of(s.Grow(1), s.Padding(6))
	heading = s.Of(s.FontSize(14), s.FontWeight(s.Bold))
	hint    = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

	badge = s.Of(s.Width(34), s.Height(34), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.RGBA(10, 132, 255, 0.18)), s.TextColor(s.Palette.Accent))
	iconButton = s.Of(s.Width(28), s.Height(28), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.RGBA(127, 127, 127, 0.2)), s.TextColor(s.Palette.Text)))
	picker = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(4), s.Radius(8),
		s.Hover(s.Background(s.RGBA(127, 127, 127, 0.2))))
	keyRow = s.Of(s.Direction(s.Horizontal), s.Gap(4), s.Padding(2), s.Radius(8),
		s.Hover(s.Background(s.RGBA(127, 127, 127, 0.2))))
	updateLink = s.Of(s.Padding(3), s.Radius(6), s.FontSize(11), s.TextColor(s.Palette.Accent),
		s.Hover(s.Background(s.RGBA(10, 132, 255, 0.18))))
	keycap = s.Of(s.Direction(s.Horizontal), s.Height(24), s.Align(s.Center), s.Justify(s.Center), s.Gap(2),
		s.Padding(5), s.Radius(6), s.Background(s.RGBA(127, 127, 127, 0.18)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong))
	side     = s.Of(s.FontSize(9), s.TextColor(s.Palette.TextMuted))
	version  = s.Of(s.Font("Menlo"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
	repoLink = s.Of(s.Width(24), s.Height(24), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.RGBA(127, 127, 127, 0.2)), s.TextColor(s.Palette.Text)))
)

// iconBtn — кнопка из одного значка; name читает VoiceOver.
func iconBtn(icon *ui.SVG, name string, click func()) {
	ui.ButtonBase().Label(name).Tooltip(name).Style(iconButton).OnClick(click).Children(func() {
		ui.Icon(icon).Style(s.Width(16), s.Height(16))
	})
}

// shortcut — кнопка с клавишами; по клику назначается новое сочетание.
func (a *app) shortcut() {
	p := a.panel
	click := func() {
		p.capturing.Set(true)
		a.keys.Capture()
	}
	ui.ButtonBase().Label(i18n.T("Изменить сочетание", "Change shortcut")).Style(keyRow).OnClick(click).Children(func() {
		ui.Show(p.capturing.Get, func() {
			ui.Box().Style(keycap).Children(func() { ui.Text(i18n.T("Нажми…", "Press keys…")).Style(hint) })
		})
		ui.Show(func() bool { return !p.capturing.Get() }, func() {
			ui.For(p.keys, func(code uint16) uint16 { return code }, func(code uint16) {
				k := hotkey.Info(code)
				ui.Box().Style(keycap).Children(func() {
					ui.Text(k.Symbol).Style(s.FontSize(13))
					if k.Side != "" {
						ui.Text(k.Side).Style(side)
					}
				})
			})
		})
	})
}

// langPicker открывает системное меню: оно стеклянное, как панель,
// в отличие от выпадающего списка native UI.
func (a *app) langPicker() {
	p := a.panel
	click := func() {
		items := make([]*mygo.MenuItem, len(langCodes))
		for i, code := range langCodes {
			items[i] = &mygo.MenuItem{
				Label:   langNames[code],
				Type:    mygo.MenuItemRadio,
				Checked: p.lang.Peek() == code,
				Click: func(*mygo.MenuItem, *mygo.Window) {
					mygo.RunOnMain(func() { p.lang.Set(code) })
				},
			}
		}
		menu, win := mygo.NewMenu(items), p.win
		// Popup ждёт закрытия меню, поэтому не из обработчика клика.
		go mygo.RunOnMain(func() { menu.Popup(win) })
	}
	ui.ButtonBase().Label(i18n.T("Язык", "Language")).Style(picker).OnClick(click).Children(func() {
		ui.Text(func() string { return langNames[p.lang.Get()] })
		ui.Icon(downIcon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
	})
}

// waveTime — сколько играет волна в шапке после открытия панели.
const waveTime = 1200 * time.Millisecond

// badgeWave — волна в шапке: при открытии панели столбики «поют» и замирают
// в форме значка.
func badgeWave() {
	rest := [...]float32{3, 8, 13, 7, 3} // высоты столбиков в сетке 18×18
	var elapsed time.Duration
	var canvas ui.Element
	loop := ui.OnFrame(func(f ui.Frame) bool {
		elapsed += f.Delta
		canvas.Repaint()
		return elapsed < waveTime
	})
	ui.Effect(func() { loop.Start() })
	canvas = ui.Box().Style(s.Width(20), s.Height(20)).Draw(func(p *ui.Painter, r ui.Rect) {
		k := r.W / 18
		done := min(elapsed.Seconds()/waveTime.Seconds(), 1)
		// Огибающая: ноль в начале и в конце, чтобы движение не обрывалось.
		env := float32(math.Sin(math.Pi * done))
		for i, h := range rest {
			jump := 3 + 10*float32(math.Abs(math.Sin(elapsed.Seconds()*9+float64(i)*1.1)))
			h = (h*(1-env) + jump*env + 1.8) * k // 1.8 — скруглённые концы
			bar := ui.Rect{X: r.X + (1.1+3.5*float32(i))*k, Y: r.Y + (r.H-h)/2, W: 1.8 * k, H: h}
			p.Fill(bar, s.Palette.Accent, 0.9*k)
		}
	})
}

// header — значок, название, состояние и выход.
func (p *panel) header() {
	ui.Row().Style(row).Children(func() {
		ui.Column().Style(badge).Children(func() {
			badgeWave()
		})
		ui.Column().Style(grow, s.Gap(1)).Children(func() {
			ui.Text("TinyASR Desktop").Style(heading)
			ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					color := s.Palette.Success
					if p.message.Get() != "" {
						color = s.Palette.Warning
					}
					return s.Of(s.Width(6), s.Height(6), s.Radius(3), s.Background(color))
				}))
				ui.Text(func() string {
					if m := p.message.Get(); m != "" {
						return m
					}
					return i18n.T("Зажми ", "Hold ") + hotkey.Label(p.keys.Get()) + i18n.T(" и говори", " and speak")
				}).Style(hint, grow)
			})
		})
		iconBtn(powerIcon, i18n.T("Выход", "Quit"), mygo.App.Quit)
	})
}

func (a *app) panelView() {
	p := a.panel
	c := ui.Current()
	c.Root().Style(s.Background(s.Transparent))
	vibrant := c.Vibrancy()

	ui.Watch(p.mode.Get, func(v, _ int) {
		go func() { a.modes <- modeCodes[v] }()
	})
	ui.Watch(p.lang.Get, func(v, _ string) {
		go func() { a.langs <- v }()
	})
	// Esc при назначении клавиши отменяет назначение, а не закрывает панель.
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !p.capturing.Peek() && time.Since(p.captured) > 300*time.Millisecond && p.win != nil {
			p.win.Close()
		}
	})

	ui.Column().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return box
		}
		return s.Of(box, s.Background(s.Palette.Surface))
	})).Children(func() {
		p.header()
		ui.Segmented(p.mode, i18n.T("Обычный", "Standard"), i18n.T("Живой", "Live"), i18n.T("По словам", "By word")).
			FillEqually().Label(i18n.T("Режим", "Mode"))
		ui.Column().Style(card).Children(func() {
			ui.Row().Style(setting).Children(func() {
				ui.Text(i18n.T("Язык", "Language")).Style(label)
				a.langPicker()
			})
			ui.Divider()
			ui.Row().Style(setting).Children(func() {
				ui.Text(i18n.T("Клавиши записи", "Record keys")).Style(label)
				a.shortcut()
			})
		})
		ui.Show(func() bool { return p.last.Get() != "" }, func() {
			ui.Column().Style(card).Children(func() {
				ui.Row().Style(setting).Children(func() {
					ui.Text(func() string {
						if r := []rune(p.last.Get()); len(r) > lastRunes {
							return string(r[:lastRunes]) + "…"
						}
						return p.last.Get()
					}).Style(label)
					iconBtn(copyIcon, i18n.T("Копировать", "Copy"), func() { mygo.Clipboard.WriteText(p.last.Peek()) })
				})
			})
		})
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return p.update.Get() == "" }, func() {
				ui.Text("tinyasr-desktop v" + mygo.App.Version()).Style(version)
			})
			ui.Show(func() bool { return p.update.Get() != "" }, func() {
				restart := func() { mygo.App.Relaunch() }
				ui.ButtonBase().Style(updateLink).OnClick(restart).Children(func() {
					ui.Text(func() string {
						return i18n.T("↻ Обновить до v", "↻ Update to v") + p.update.Get() +
							i18n.T(" и перезапустить", " and restart")
					})
				})
			})
			ui.Box().Style(grow)
			click := func() { go mygo.Shell.OpenExternal(repoURL) }
			ui.ButtonBase().Label(i18n.T("Репозиторий на GitHub", "GitHub repository")).Tooltip(i18n.T("Открыть на GitHub", "Open on GitHub")).Style(repoLink).OnClick(click).Children(func() {
				ui.Icon(githubIcon).Style(s.Width(14), s.Height(14))
			})
		})
	})
}

package main

import (
	_ "embed"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"voice-tray/internal/caret"
)

const (
	overlayW, overlayH = 150, 34
	overlayGap         = 8
)

// «Поп»: пузырёк вверх на старте, вниз на стопе.
var (
	//go:embed sounds/start.wav
	startWAV []byte
	//go:embed sounds/stop.wav
	stopWAV []byte
)

// writeSound кладёт звук в папку данных: afplay играет только файлы.
func writeSound(dir, name string, data []byte) (string, error) {
	path := filepath.Join(dir, name)
	return path, os.WriteFile(path, data, 0o600)
}

// overlay — поп-овер «идёт запись». Не берёт фокус и не ловит клики.
type overlay struct {
	win  *mygo.Window
	text *ui.Signal[string]
}

// newOverlay вызывается на главном потоке после запуска приложения.
func newOverlay() *overlay {
	o := &overlay{text: ui.NewSignal("")}
	o.win = mygo.NewWindow(mygo.WindowOptions{
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		DisableFocus:  true,
		DisableShadow: true,
		Width:         overlayW,
		Height:        overlayH,
		Content: ui.View(func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Align(s.Center), s.Justify(s.Center),
				s.Radius(overlayH/2), s.Background(s.RGBA(28, 28, 30, 0.92)),
			).Children(func() {
				ui.Text(o.text).Style(s.TextColor(s.RGB(255, 255, 255)), s.FontSize(13))
			})
		}),
	})
	o.win.SetIgnoreMouseEvents(true)
	return o
}

// show ставит поп-овер над текстовым курсором, а если его не видно — у мыши.
func (o *overlay) show(text string) {
	var x, top, bottom int
	if r, ok := caret.Find(); ok {
		x, top, bottom = int(r.X), int(r.Y), int(r.Y+r.H)
	} else {
		p := mygo.Screen.CursorScreenPoint()
		x, top, bottom = p.X, p.Y, p.Y+16
	}
	area := mygo.Screen.DisplayNearestPoint(mygo.Point{X: x, Y: top}).WorkArea
	y := top - overlayH - overlayGap
	if y < area.Y {
		y = bottom + overlayGap
	}
	x = max(area.X, min(x, area.X+area.Width-overlayW))
	mygo.RunOnMain(func() {
		o.text.Set(text)
		o.win.SetPosition(x, y)
		o.win.ShowInactive()
	})
}

func (o *overlay) setText(text string) {
	mygo.RunOnMain(func() { o.text.Set(text) })
}

func (o *overlay) hide() { o.win.Hide() }

func play(path string) {
	cmd := exec.Command("afplay", path)
	if err := cmd.Start(); err != nil {
		log.Print(err)
		return
	}
	go func() { _ = cmd.Wait() }()
}

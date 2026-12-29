package main

import (
	"log"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"tinyasr-desktop/internal/asr"
	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/hotkey"
	"tinyasr-desktop/internal/paste"
	"tinyasr-desktop/internal/recorder"
)

const (
	// Нажатия короче — случайные.
	minHold = 300 * time.Millisecond
	// Звук и поп-овер с задержкой, чтобы не срабатывать на шорткатах с той же клавишей.
	feedbackDelay = 150 * time.Millisecond
)

type take struct {
	session *asr.Session
	rec     *recorder.Recording
	started time.Time
	shown   bool         // звук и поп-овер уже показаны
	mode    string       // режим на момент начала записи
	clicked *atomic.Bool // щёлкнули мышью: по словам больше не правим
}

// run — единственная горутина, владеющая состоянием записи и настройками.
func (a *app) run() {
	var cur *take
	var feedback <-chan time.Time
	for {
		select {
		case <-feedback:
			if cur != nil {
				cur.shown = true
				play(a.soundStart)
				a.over.show(cur.rec.Level, cur.mode == config.ModePreview)
			}
		case lang := <-a.langs:
			a.cfg.Lang = lang
			a.save()
		case mode := <-a.modes:
			a.cfg.Mode = mode
			a.save()
		case keys := <-a.pastes:
			a.cfg.Paste = keys
			a.save()
		case e := <-a.keys.Events:
			switch {
			case e.Kind == hotkey.Down && cur == nil:
				if cur = a.begin(); cur != nil {
					feedback = time.After(feedbackDelay)
				}
			case e.Kind == hotkey.Up && cur != nil:
				a.finish(cur)
				cur = nil
			case e.Kind == hotkey.Click && cur != nil:
				cur.clicked.Store(true)
			case e.Kind == hotkey.Cancel && cur != nil:
				a.abort(cur)
				cur = nil
			case e.Kind == hotkey.Captured:
				a.cfg.Keys = e.Codes
				a.save()
				mygo.RunOnMain(func() { a.panel.keyCaptured(e.Codes) })
			}
		}
	}
}

func (a *app) begin() *take {
	mode := a.cfg.Mode
	var live func(string)
	clicked := new(atomic.Bool)
	switch mode {
	case config.ModePreview:
		live = a.over.text
	case config.ModeWords:
		live = a.wordTyper(clicked)
	}
	s, err := asr.Start(a.engine, a.cfg.Lang, live)
	if err != nil {
		a.fail(err)
		return nil
	}
	rec, err := recorder.Start(s.Push)
	if err != nil {
		s.Abort()
		a.fail(err)
		return nil
	}
	a.status(stateRecording, "")
	return &take{session: s, rec: rec, started: time.Now(), mode: mode, clicked: clicked}
}

// wordTyper держит в поле текущий черновик: стирает разошедшийся хвост и допечатывает.
func (a *app) wordTyper(stop *atomic.Bool) func(string) {
	var typed []rune
	return func(draft string) {
		next := []rune(draft)
		// После щелчка курсор мог уехать, и стирание задело бы чужой текст.
		if stop.Load() || len(next) == 0 {
			return
		}
		same := 0
		for same < len(typed) && same < len(next) && typed[same] == next[same] {
			same++
		}
		if err := paste.Erase(len(typed) - same); err != nil {
			a.fail(err)
			return
		}
		if err := paste.Type(string(next[same:])); err != nil {
			a.fail(err)
			return
		}
		typed = next
	}
}

func (a *app) abort(t *take) {
	_ = t.rec.Stop()
	t.session.Abort()
	a.over.hide()
	a.status(stateIdle, "")
}

func (a *app) finish(t *take) {
	if time.Since(t.started) < minHold {
		a.abort(t)
		return
	}
	released := time.Now()
	a.status(stateIdle, "")
	if err := t.rec.Stop(); err != nil {
		log.Print(err)
	}
	// После остановки микрофона, чтобы звук не попал в запись.
	if t.shown {
		play(a.soundStop)
		a.over.busy()
	}
	text, err := t.session.Finish()
	// Прячем до вставки: она ещё полсекунды ждёт, чтобы вернуть буфер.
	a.over.hide()
	if err != nil {
		a.fail(err)
		return
	}
	if text != "" {
		mygo.RunOnMain(func() { a.panel.last.Set(text) })
	}
	// В режиме «по словам» текст уже в поле.
	if t.mode != config.ModeWords && text != "" {
		if err := a.insert(text, released); err != nil {
			a.fail(err)
			return
		}
	}
	a.status(stateIdle, "")
}

func (a *app) save() {
	if err := config.Save(a.dir, a.cfg); err != nil {
		a.fail(err)
	}
}

func (a *app) fail(err error) {
	log.Print(err)
	a.status(stateWarning, err.Error())
}

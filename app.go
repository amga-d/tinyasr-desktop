package main

import (
	"log"
	"time"

	"voice-tray/internal/asr"
	"voice-tray/internal/config"
	"voice-tray/internal/hotkey"
	"voice-tray/internal/paste"
	"voice-tray/internal/recorder"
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
	shown   bool // звук и поп-овер уже показаны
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
				a.over.show(cur.rec.Level)
			}
		case lang := <-a.langs:
			a.cfg.Lang = lang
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
			case e.Kind == hotkey.Cancel && cur != nil:
				a.abort(cur)
				cur = nil
			case e.Kind == hotkey.Captured:
				a.cfg.Key = e.Code
				a.save()
				a.showKey(e.Code)
			}
		}
	}
}

func (a *app) begin() *take {
	s, err := asr.Start(a.dir, a.cfg.Lang)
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
	a.status("🔴", "Запись…")
	return &take{session: s, rec: rec, started: time.Now()}
}

func (a *app) abort(t *take) {
	_ = t.rec.Stop()
	t.session.Abort()
	a.over.hide()
	a.status(iconIdle, "Готов")
}

func (a *app) finish(t *take) {
	if time.Since(t.started) < minHold {
		a.abort(t)
		return
	}
	a.status("⏳", "Распознаю…")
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
		if err := paste.Text(text); err != nil {
			a.fail(err)
			return
		}
	}
	a.status(iconIdle, "Готов")
}

func (a *app) save() {
	if err := config.Save(a.dir, a.cfg); err != nil {
		a.fail(err)
	}
}

func (a *app) fail(err error) {
	log.Print(err)
	a.status("⚠️", err.Error())
}

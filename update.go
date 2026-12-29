package main

import (
	"context"
	"log"
	"time"

	"github.com/egoist/mygo"
)

// autoUpdate тихо ставит новые версии из релизов GitHub: при запуске и раз в
// несколько часов. Новая версия заработает со следующего запуска; ready
// вызывается, когда она скачана.
func autoUpdate(ready func(version string)) {
	if !mygo.Updater.Enabled() {
		return
	}
	var installed string
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		up, err := mygo.Updater.Check(ctx)
		if err == nil && up != nil && up.Version != installed {
			if err = up.Install(ctx, nil); err == nil {
				installed = up.Version
				ready(installed)
			}
		}
		cancel()
		if err != nil {
			log.Print("обновление: ", err)
		}
		time.Sleep(6 * time.Hour)
	}
}

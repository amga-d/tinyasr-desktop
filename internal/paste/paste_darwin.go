// Package paste вставляет текст в активное поле: буфер обмена и ⌘V.
package paste

import (
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

const (
	keyV        = 9
	flagCommand = 0x100000
)

var (
	createKey func(source uintptr, code uint16, down bool) uintptr
	setFlags  func(event uintptr, flags uint64)
	post      func(tap uint32, event uintptr)
	release   func(ref uintptr)
	loadOnce  sync.Once
	loadErr   error
)

func load() {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_GLOBAL)
	if err != nil {
		loadErr = err
		return
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL)
	if err != nil {
		loadErr = err
		return
	}
	purego.RegisterLibFunc(&createKey, cg, "CGEventCreateKeyboardEvent")
	purego.RegisterLibFunc(&setFlags, cg, "CGEventSetFlags")
	purego.RegisterLibFunc(&post, cg, "CGEventPost")
	purego.RegisterLibFunc(&release, cf, "CFRelease")
}

// Text вставляет text и восстанавливает прежний текст буфера.
// Нетекстовое содержимое буфера (картинки, файлы) не восстанавливается.
func Text(text string) error {
	loadOnce.Do(load)
	if loadErr != nil {
		return loadErr
	}
	old := mygo.Clipboard.ReadText()
	mygo.Clipboard.WriteText(text)
	for _, down := range []bool{true, false} {
		ev := createKey(0, keyV, down)
		setFlags(ev, flagCommand)
		post(0, ev)
		release(ev)
	}
	if old != "" {
		// Даём приложению прочитать буфер до восстановления.
		time.Sleep(500 * time.Millisecond)
		mygo.Clipboard.WriteText(old)
	}
	return nil
}

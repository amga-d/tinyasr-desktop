// Package paste вставляет текст в активное поле: через ⌘V или набором.
package paste

import (
	"sync"
	"time"
	"unicode/utf16"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

const (
	keyV         = 9
	keyBackspace = 51
	flagCommand  = 0x100000
)

// Событие клавиатуры несёт ограниченное число символов UTF-16.
const maxUnits = 20

var (
	setString func(event uintptr, length int, units *uint16)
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
	purego.RegisterLibFunc(&setString, cg, "CGEventKeyboardSetUnicodeString")
	purego.RegisterLibFunc(&setFlags, cg, "CGEventSetFlags")
	purego.RegisterLibFunc(&post, cg, "CGEventPost")
	purego.RegisterLibFunc(&release, cf, "CFRelease")
}

// Type печатает text в активное поле, не трогая буфер обмена.
func Type(text string) error {
	loadOnce.Do(load)
	if loadErr != nil {
		return loadErr
	}
	units := utf16.Encode([]rune(text))
	for len(units) > 0 {
		n := min(len(units), maxUnits)
		// Не разрываем суррогатную пару.
		if n < len(units) && utf16.IsSurrogate(rune(units[n-1])) && units[n-1] < 0xDC00 {
			n--
		}
		for _, down := range []bool{true, false} {
			ev := createKey(0, 0, down)
			// Без модификаторов: клавиша записи в этот момент зажата.
			setFlags(ev, 0)
			setString(ev, n, &units[0])
			post(0, ev)
			release(ev)
		}
		units = units[n:]
		time.Sleep(3 * time.Millisecond)
	}
	return nil
}

// Erase стирает n символов перед курсором.
func Erase(n int) error {
	loadOnce.Do(load)
	if loadErr != nil {
		return loadErr
	}
	for range n {
		for _, down := range []bool{true, false} {
			ev := createKey(0, keyBackspace, down)
			// Без модификаторов: с зажатым ⌘ стёрлась бы вся строка.
			setFlags(ev, 0)
			post(0, ev)
			release(ev)
		}
		time.Sleep(time.Millisecond)
	}
	return nil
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

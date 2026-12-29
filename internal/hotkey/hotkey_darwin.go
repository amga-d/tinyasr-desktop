// Package hotkey следит за одной клавишей через CGEventTap.
package hotkey

import (
	"errors"
	"os"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
)

type Kind int

const (
	Down     Kind = iota // клавишу зажали
	Up                   // отпустили
	Cancel               // пока держали, нажали другую: это был шорткат
	Captured             // режим назначения: пойманная клавиша в Code
	Click                // пока держали, щёлкнули мышью: курсор мог переехать
)

type Event struct {
	Kind Kind
	Code uint16
}

const (
	typeLeftMouse    = 1
	typeRightMouse   = 3
	typeKeyDown      = 10
	typeKeyUp        = 11
	typeFlagsChanged = 12
	typeTimeout      = 0xFFFFFFFE
	typeUserInput    = 0xFFFFFFFF
	fieldKeycode     = 9
	fieldSourcePID   = 41
	keyEscape        = 53
)

var (
	tapCreate   func(tap, place, options uint32, mask uint64, callback, info uintptr) uintptr
	tapEnable   func(tap uintptr, enable bool)
	getField    func(event uintptr, field uint32) int64
	getFlags    func(event uintptr) uint64
	newSource   func(alloc, port uintptr, order int) uintptr
	currentLoop func() uintptr
	addSource   func(loop, source, mode uintptr)
	runLoop     func()
	commonModes uintptr
	loadOnce    sync.Once
	loadErr     error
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
	purego.RegisterLibFunc(&tapCreate, cg, "CGEventTapCreate")
	purego.RegisterLibFunc(&tapEnable, cg, "CGEventTapEnable")
	purego.RegisterLibFunc(&getField, cg, "CGEventGetIntegerValueField")
	purego.RegisterLibFunc(&getFlags, cg, "CGEventGetFlags")
	purego.RegisterLibFunc(&newSource, cf, "CFMachPortCreateRunLoopSource")
	purego.RegisterLibFunc(&currentLoop, cf, "CFRunLoopGetCurrent")
	purego.RegisterLibFunc(&addSource, cf, "CFRunLoopAddSource")
	purego.RegisterLibFunc(&runLoop, cf, "CFRunLoopRun")
	sym, err := purego.Dlsym(cf, "kCFRunLoopCommonModes")
	if err != nil {
		loadErr = err
		return
	}
	commonModes = deref(sym)
}

// Listener сообщает о нажатиях выбранной клавиши в канал Events.
type Listener struct {
	Events chan Event

	mu      sync.Mutex
	code    uint16
	held    bool
	capture bool
	tap     uintptr
}

func New(code uint16) *Listener {
	return &Listener{Events: make(chan Event, 16), code: code}
}

// SetKey меняет отслеживаемую клавишу.
func (l *Listener) SetKey(code uint16) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.code, l.held = code, false
}

// Capture: следующий модификатор или F-клавиша придёт событием Captured, Esc отменяет.
func (l *Listener) Capture() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.capture, l.held = true, false
}

// Start создаёт перехватчик. Без разрешения Accessibility возвращает ошибку.
func (l *Listener) Start() error {
	loadOnce.Do(load)
	if loadErr != nil {
		return loadErr
	}
	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		const mask = 1<<typeLeftMouse | 1<<typeRightMouse | 1<<typeKeyDown | 1<<typeKeyUp | 1<<typeFlagsChanged
		// session tap, в начало очереди, только слушаем
		tap := tapCreate(1, 0, 1, mask, purego.NewCallback(l.handle), 0)
		if tap == 0 {
			ready <- errors.New("нет доступа к клавиатуре (Accessibility)")
			return
		}
		l.tap = tap
		addSource(currentLoop(), newSource(0, tap, 0), commonModes)
		ready <- nil
		runLoop()
	}()
	return <-ready
}

func (l *Listener) handle(_ uintptr, typ uint32, event, _ uintptr) uintptr {
	if typ == typeTimeout || typ == typeUserInput {
		tapEnable(l.tap, true)
		return event
	}
	// То, что печатаем сами, не должно считаться нажатой клавишей и отменять запись.
	if getField(event, fieldSourcePID) == int64(os.Getpid()) {
		return event
	}
	if typ == typeLeftMouse || typ == typeRightMouse {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.held {
			l.send(Event{Kind: Click})
		}
		return event
	}
	code := uint16(getField(event, fieldKeycode))
	mask, isModifier := modifierFlags[code]
	var down bool
	switch {
	case typ == typeFlagsChanged && isModifier:
		down = getFlags(event)&mask != 0
	case typ == typeKeyDown:
		down = true
	case typ == typeKeyUp:
	default:
		return event
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case l.capture:
		if !down {
			break
		}
		if code == keyEscape {
			l.capture = false
			l.send(Event{Kind: Captured, Code: l.code})
		} else if _, ok := names[code]; ok {
			l.capture, l.code = false, code
			l.send(Event{Kind: Captured, Code: code})
		}
	case code == l.code:
		if down && !l.held {
			l.held = true
			l.send(Event{Kind: Down})
		} else if !down && l.held {
			l.held = false
			l.send(Event{Kind: Up})
		}
	case down && l.held:
		l.held = false
		l.send(Event{Kind: Cancel})
	}
	return event
}

// send не блокирует: колбэк перехватчика должен отвечать быстро.
func (l *Listener) send(e Event) {
	select {
	case l.Events <- e:
	default:
	}
}

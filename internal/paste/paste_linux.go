// Package paste вставляет текст в активное поле.
package paste

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/godbus/dbus/v5"

	"tinyasr-desktop/internal/i18n"
	"tinyasr-desktop/internal/portal"
)

// Способы вставки.
const (
	KeysAuto  = "" // по активному приложению
	KeysPlain = "ctrl-v"
	KeysShift = "ctrl-shift-v"
)

const (
	keysymControl = 0xffe3
	keysymShift   = 0xffe1
	keysymV       = 0x0076
	keysymShiftV  = 0x0056

	deviceKeyboard = 1
	keepForever    = 2 // persist_mode: разрешение действует, пока его не отзовут

	tokenFile = "remote-desktop-token"
)

var (
	mu  sync.Mutex
	dir string

	// Подменяются в тестах.
	readClipboard  = systemRead
	writeClipboard = systemWrite
	currentApp     = activeApp
)

// Init задаёт папку, где хранится выданное разрешение.
func Init(dataDir string) { dir = dataDir }

// keyboard — сеанс, в котором можно нажимать клавиши.
type keyboard struct {
	conn    *portal.Conn
	session dbus.ObjectPath
}

// open начинает сеанс. Без сохранённого разрешения система спросит пользователя.
func open(ctx context.Context) (*keyboard, error) {
	c, err := portal.Open()
	if err != nil {
		return nil, err
	}
	k, err := start(ctx, c)
	if err != nil {
		c.Close()
		if errors.Is(err, portal.ErrDenied) {
			return nil, errors.New(i18n.T("нет разрешения на ввод текста", "no permission to paste text"))
		}
		return nil, err
	}
	return k, nil
}

func start(ctx context.Context, c *portal.Conn) (*keyboard, error) {
	if c.Version(portal.RemoteDesktop) == 0 {
		return nil, errors.New(i18n.T("рабочий стол не разрешает ввод в другие окна", "this desktop does not let apps paste into other windows"))
	}
	session, err := c.Session(ctx, portal.RemoteDesktop)
	if err != nil {
		return nil, err
	}
	opts := portal.Options{
		"types":        dbus.MakeVariant(uint32(deviceKeyboard)),
		"persist_mode": dbus.MakeVariant(uint32(keepForever)),
	}
	if token := loadToken(); token != "" {
		opts["restore_token"] = dbus.MakeVariant(token)
	}
	if _, err := c.Request(ctx, portal.RemoteDesktop+".SelectDevices", opts, session); err != nil {
		return nil, err
	}
	res, err := c.Request(ctx, portal.RemoteDesktop+".Start", nil, session, "")
	if err != nil {
		return nil, err
	}
	if devices, _ := res["devices"].Value().(uint32); devices&deviceKeyboard == 0 {
		return nil, portal.ErrDenied
	}
	// Токен одноразовый: каждый сеанс выдаёт следующий.
	if token, _ := res["restore_token"].Value().(string); token != "" {
		if err := os.WriteFile(filepath.Join(dir, tokenFile), []byte(token), 0o600); err != nil {
			return nil, err
		}
	}
	return &keyboard{c, session}, nil
}

func loadToken() string {
	b, _ := os.ReadFile(filepath.Join(dir, tokenFile))
	return string(b)
}

func (k *keyboard) close() {
	k.conn.CloseSession(k.session)
	k.conn.Close()
}

// press нажимает клавиши по порядку и отпускает в обратном. Нажатое
// отпускается и после ошибки, иначе Ctrl остался бы зажатым.
func (k *keyboard) press(ctx context.Context, keysyms ...int32) (err error) {
	send := func(sym int32, state uint32) error {
		return k.conn.Call(ctx, portal.RemoteDesktop+".NotifyKeyboardKeysym", k.session, portal.Options{}, sym, state)
	}
	var down []int32
	for _, sym := range keysyms {
		if err = send(sym, 1); err != nil {
			break
		}
		down = append(down, sym)
	}
	for i := len(down) - 1; i >= 0; i-- {
		err = errors.Join(err, send(down[i], 0))
	}
	return err
}

// Prepare заранее просит разрешение, чтобы вопрос не появился во время вставки.
func Prepare(ctx context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	if loadToken() != "" {
		return nil
	}
	k, err := open(ctx)
	if err != nil {
		return err
	}
	k.close()
	return nil
}

// Text вставляет text и восстанавливает прежний текст буфера.
// Если вставить не вышло, text остаётся в буфере, чтобы не потеряться.
func Text(text, keys string) error {
	mu.Lock()
	defer mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	combo := []int32{keysymControl, keysymV}
	if keys == KeysShift || keys != KeysPlain && isTerminal(currentApp()) {
		combo = []int32{keysymControl, keysymShift, keysymShiftV}
	}
	old := readClipboard()
	if err := writeClipboard(text); err != nil {
		return err
	}
	// Сеанс короткий: пока он открыт, система показывает значок управления.
	k, err := open(ctx)
	if err != nil {
		return err
	}
	defer k.close()
	if err := k.press(ctx, combo...); err != nil {
		return err
	}
	// Даём приложению прочитать буфер до восстановления.
	time.Sleep(500 * time.Millisecond)
	if old != "" {
		return writeClipboard(old)
	}
	return nil
}

// Type и Erase нужны режиму «по словам», которого в Linux нет: Wayland сложил бы
// набираемое с зажатыми клавишами записи.
func Type(string) error { return errors.ErrUnsupported }

func Erase(int) error { return errors.ErrUnsupported }

// useWlClipboard: KDE не отдаёт буфер окнам без фокуса, но пускает wl-clipboard.
// В GNOME наоборот: wl-copy ненадолго забирает фокус, а XWayland работает.
func useWlClipboard() bool {
	if os.Getenv("WAYLAND_DISPLAY") == "" || strings.Contains(os.Getenv("XDG_CURRENT_DESKTOP"), "GNOME") {
		return false
	}
	_, err := exec.LookPath("wl-copy")
	return err == nil
}

func systemRead() string {
	if useWlClipboard() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "wl-paste", "--no-newline", "--type", "text").Output()
		if err != nil {
			return ""
		}
		return string(out)
	}
	return mygo.Clipboard.ReadText()
}

func systemWrite(text string) error {
	if useWlClipboard() {
		cmd := exec.Command("wl-copy", "--type", "text/plain;charset=utf-8")
		cmd.Stdin = bytes.NewReader([]byte(text))
		return cmd.Run()
	}
	mygo.Clipboard.WriteText(text)
	return nil
}

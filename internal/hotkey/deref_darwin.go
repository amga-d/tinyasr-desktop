package hotkey

import "unsafe"

// deref читает указатель по адресу C-символа.
func deref(sym uintptr) uintptr {
	return **(**uintptr)(unsafe.Pointer(&sym))
}

// Package caret находит текстовый курсор в активном приложении.
package caret

// Rect в экранных координатах, начало сверху слева.
type Rect struct{ X, Y, W, H float64 }

// Find: Wayland не сообщает приложениям, где чужие окна и курсор в них.
func Find() (r Rect, ok bool) { return r, false }

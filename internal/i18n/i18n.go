// Package i18n выбирает язык интерфейса: русский или английский.
package i18n

// Russian ставится один раз при запуске по языку системы.
var Russian bool

// T возвращает строку на языке интерфейса.
func T(ru, en string) string {
	if Russian {
		return ru
	}
	return en
}

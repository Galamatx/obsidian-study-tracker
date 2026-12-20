// Package format превращает числа в текст для людей. Минуты и дни недели — для страницы,
// у бота они свои, на английском.
package format

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

// Weekdays начинаются с понедельника, как и недели в stats.
var Weekdays = [7]string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"}

// Minutes: 150 -> "2 ч 30 мин".
func Minutes(minutes int) string {
	h, m := minutes/60, minutes%60
	switch {
	case h == 0:
		return fmt.Sprintf("%d мин", m)
	case m == 0:
		return fmt.Sprintf("%d ч", h)
	default:
		return fmt.Sprintf("%d ч %d мин", h, m)
	}
}

// Title делает первую букву заглавной. Через руны, а не байты:
// кириллическая буква занимает два байта, и s[:1] её бы разрезал.
func Title(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

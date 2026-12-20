// Package format превращает числа в текст для людей. Нужен и странице, и боту.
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

// Days склоняет: 1 день, 2 дня, 5 дней.
func Days(n int) string {
	word := "дней"
	// 11–14 — исключение: 11 дней, хотя 21 день
	if n%100 < 11 || n%100 > 14 {
		switch n % 10 {
		case 1:
			word = "день"
		case 2, 3, 4:
			word = "дня"
		}
	}
	return fmt.Sprintf("%d %s", n, word)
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

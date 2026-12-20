package web

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
)

// Больше семи цветов глаз уже путает, остальное складываем в «другое».
const maxSubjects = 7

var weekdays = [7]string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"}

// chart — данные в том виде, в каком их ждёт Chart.js.
type chart struct {
	Labels []string `json:"labels"`
	Series []series `json:"series"`
}

type series struct {
	Name    string `json:"name"`
	Minutes []int  `json:"minutes"` // по числу на каждый день недели
	Other   bool   `json:"other"`
}

func buildChart(week stats.Week) chart {
	// Порядок в map случайный, и цвета прыгали бы при каждом обновлении.
	// Поэтому сортируем: сначала где больше минут, при равенстве по алфавиту.
	subjects := slices.SortedFunc(maps.Keys(week.Subjects), func(a, b string) int {
		return cmp.Or(
			cmp.Compare(week.Subjects[b], week.Subjects[a]),
			cmp.Compare(a, b),
		)
	})

	c := chart{Labels: make([]string, 0, len(week.Days)), Series: []series{}}
	for i, day := range week.Days {
		c.Labels = append(c.Labels, weekdays[i]+" "+day.Date[len("2026-01-"):])
	}

	for i, subject := range subjects {
		if i <= maxSubjects {
			name, other := title(subject), false
			if i == maxSubjects {
				name, other = "Другое", true
			}
			c.Series = append(c.Series, series{Name: name, Minutes: make([]int, len(week.Days)), Other: other})
		}
		target := c.Series[min(i, maxSubjects)].Minutes
		for d, day := range week.Days {
			target[d] += day.Subjects[subject]
		}
	}
	return c
}

func formatMinutes(minutes int) string {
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

// title делает первую букву заглавной. Через руны, а не байты:
// кириллическая буква занимает два байта, и s[:1] её бы разрезал.
func title(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

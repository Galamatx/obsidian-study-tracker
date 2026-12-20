package web

import (
	"github.com/Galamatx/obsidian-study-tracker/internal/format"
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
	subjects := stats.TopSubjects(week.Subjects)

	c := chart{Labels: make([]string, 0, len(week.Days)), Series: []series{}}
	for i, day := range week.Days {
		c.Labels = append(c.Labels, weekdays[i]+" "+day.Date[len("2026-01-"):])
	}

	for i, subject := range subjects {
		if i <= maxSubjects {
			name, other := format.Title(subject), false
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

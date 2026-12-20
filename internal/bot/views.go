package bot

import (
	"fmt"
	"html"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Galamatx/obsidian-study-tracker/internal/format"
	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
)

// Здесь только внешний вид сообщений. Хочешь поменять дизайн — тебе сюда.

const (
	maxTasks      = 20 // у Telegram лимит 4096 символов на сообщение
	buttonsInRow  = 5
	progressCells = 10
	weekBarCells  = 8
)

var (
	todayButton = button{"Сегодня", "today"}
	weekButton  = button{"Неделя", "week"}
)

// dayView — экран дня: часы, прогресс, задачи и кнопки к ним.
func dayView(date string, isToday bool, day parser.Day, streak stats.Streak) reply {
	var sb strings.Builder

	title := "Сегодня"
	if !isToday {
		title = shortDate(date)
	}
	total := 0
	for _, minutes := range day.Minutes {
		total += minutes
	}
	fmt.Fprintf(&sb, "<b>%s · %s</b>\n", title, format.Minutes(total))
	writeSubjects(&sb, day.Minutes)
	if isToday && streak.Days > 0 {
		fmt.Fprintf(&sb, "Серия %s: %s\n", subjectName(streak.Subject), format.Days(streak.Days))
	}

	refresh := []button{weekButton, {"Обновить", "today"}}
	if !isToday {
		refresh = []button{todayButton, weekButton}
	}
	if len(day.Tasks) == 0 {
		return reply{text: sb.String(), buttons: [][]button{refresh}}
	}

	open, done := splitTasks(day.Tasks)
	fmt.Fprintf(&sb, "\n<b>Задачи</b>  %s  %d из %d\n", progress(len(done), len(day.Tasks)), len(done), len(day.Tasks))
	if len(open) == 0 {
		sb.WriteString("\nВсё сделано 🎉\n")
	}
	buttons := writeOpenTasks(&sb, date, open, maxTasks)
	writeDoneTasks(&sb, done)
	return reply{text: sb.String(), buttons: append(buttons, refresh)}
}

func weekView(week stats.Week) reply {
	var sb strings.Builder
	fmt.Fprintf(&sb, "<b>Неделя · %s</b>\n\n", format.Minutes(week.Total))

	longest := 0
	for _, day := range week.Days {
		longest = max(longest, day.Total)
	}
	// в <pre> все буквы одной ширины, поэтому столбики встают ровно
	sb.WriteString("<pre>")
	for i, day := range week.Days {
		if day.Total == 0 {
			fmt.Fprintf(&sb, "%s  –\n", format.Weekdays[i])
			continue
		}
		cells := max(1, day.Total*weekBarCells/longest)
		fmt.Fprintf(&sb, "%s  %s %s\n", format.Weekdays[i],
			padRight(format.Minutes(day.Total), 12), strings.Repeat("▇", cells))
	}
	sb.WriteString("</pre>\n")
	writeSubjects(&sb, week.Subjects)
	return reply{text: sb.String(), buttons: [][]button{{todayButton}}}
}

// writeOpenTasks пишет нумерованный список и возвращает кнопки с теми же номерами.
func writeOpenTasks(sb *strings.Builder, date string, open []parser.Task, limit int) [][]button {
	var rows [][]button
	for i, task := range open[:min(len(open), limit)] {
		fmt.Fprintf(sb, "\n%d. %s", i+1, taskHTML(task.Text))

		if i%buttonsInRow == 0 {
			rows = append(rows, nil)
		}
		row := &rows[len(rows)-1]
		*row = append(*row, button{fmt.Sprintf("✓ %d", i+1), taskData("done", date, task.ID())})
	}
	if len(open) > 0 {
		sb.WriteString("\n")
	}
	if rest := len(open) - limit; rest > 0 {
		fmt.Fprintf(sb, "…и ещё %d\n", rest)
	}
	return rows
}

// Сделанное прячем в цитату, которая разворачивается по нажатию.
func writeDoneTasks(sb *strings.Builder, done []parser.Task) {
	if len(done) == 0 {
		return
	}
	sb.WriteString("\n<blockquote expandable>Сделано:")
	for _, task := range done[:min(len(done), maxTasks)] {
		sb.WriteString("\n✓ " + taskHTML(task.Text))
	}
	sb.WriteString("</blockquote>\n")
}

func writeSubjects(sb *strings.Builder, subjects map[string]int) {
	if len(subjects) == 0 {
		return
	}
	var parts []string
	for _, subject := range stats.TopSubjects(subjects) {
		parts = append(parts, subjectName(subject)+" "+format.Minutes(subjects[subject]))
	}
	sb.WriteString(strings.Join(parts, " · ") + "\n")
}

func splitTasks(tasks []parser.Task) (open, done []parser.Task) {
	for _, task := range tasks {
		if task.Done {
			done = append(done, task)
		} else {
			open = append(open, task)
		}
	}
	return open, done
}

func progress(done, total int) string {
	filled := done * progressCells / total
	if done > 0 {
		filled = max(1, filled) // первая же задача должна быть заметна
	}
	return strings.Repeat("▰", filled) + strings.Repeat("▱", progressCells-filled)
}

// padRight нужен, потому что ширину считаем в буквах, а не в байтах.
func padRight(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-utf8.RuneCountInString(s)))
}

func subjectName(subject string) string {
	return html.EscapeString(format.Title(subject))
}

func shortDate(date string) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return html.EscapeString(date)
	}
	return t.Format("02.01")
}

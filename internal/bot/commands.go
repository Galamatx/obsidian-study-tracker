package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/format"
	"github.com/Galamatx/obsidian-study-tracker/internal/notes"
	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
)

const help = `Я считаю часы учёбы по твоим заметкам.

Чтобы записать часы, напиши: go 1.5h, french 30m

/today — часы и задачи на сегодня
/week — итоги недели
/streak — серия дней
/streak french — серия по другому предмету
/remind — напоминание прямо сейчас`

// command про Telegram ничего не знает: текст на входе, текст на выходе.
// Поэтому тестам не нужны ни сеть, ни токен.
func (b *Bot) command(ctx context.Context, text string) (string, error) {
	name, arg, _ := strings.Cut(strings.TrimSpace(text), " ")
	// в группах команда приходит как /today@имя_бота
	name, _, _ = strings.Cut(name, "@")

	switch strings.ToLower(name) {
	case "/today":
		return b.today(ctx)
	case "/week":
		return b.week(ctx)
	case "/streak":
		return b.streak(ctx, arg)
	case "/remind":
		text, err := b.reminder(ctx)
		if err == nil && text == "" {
			text = "На сегодня всё сделано 🎉"
		}
		return text, err
	}

	if subject, minutes, ok := parser.ParseEntry(text); ok {
		return b.addTime(subject, minutes)
	}
	return help, nil
}

// addTime пишет в заметку, а не в базу. Базу потом обновит watcher,
// как после обычной правки в Obsidian.
func (b *Bot) addTime(subject string, minutes int) (string, error) {
	total, err := b.notes.AddTime(b.now().Format(time.DateOnly), subject, minutes)
	switch {
	case errors.Is(err, notes.ErrBadSubject):
		return "Не понял название предмета. Пиши просто: go 1.5h", nil
	case errors.Is(err, notes.ErrTooMuch):
		return "Получается больше 24 часов за день. Ничего не записал.", nil
	case err != nil:
		return "", err
	}
	return fmt.Sprintf("Записал: %s +%s\nСегодня всего: %s",
		format.Title(subject), format.Minutes(minutes), format.Minutes(total)), nil
}

func (b *Bot) today(ctx context.Context) (string, error) {
	now := b.now()
	st, err := b.stats.Day(ctx, now)
	if err != nil {
		return "", err
	}
	day, err := b.store.Day(ctx, now.Format(time.DateOnly))
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Сегодня: %s\n", format.Minutes(st.Total))
	writeSubjects(&sb, st.Subjects)
	writeTasks(&sb, day.Tasks)
	return sb.String(), nil
}

func (b *Bot) week(ctx context.Context) (string, error) {
	week, err := b.stats.Week(ctx, b.now())
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Эта неделя: %s\n", format.Minutes(week.Total))
	writeSubjects(&sb, week.Subjects)
	return sb.String(), nil
}

func (b *Bot) streak(ctx context.Context, subject string) (string, error) {
	if strings.TrimSpace(subject) == "" {
		subject = b.cfg.StreakSubject
	}
	streak, err := b.stats.Streak(ctx, subject, b.now())
	if err != nil {
		return "", err
	}

	name := format.Title(streak.Subject)
	if streak.Days == 0 {
		return fmt.Sprintf("%s: серии пока нет. Начни сегодня!", name), nil
	}
	return fmt.Sprintf("🔥 %s: %s подряд", name, format.Days(streak.Days)), nil
}

func writeSubjects(sb *strings.Builder, subjects map[string]int) {
	for _, subject := range stats.TopSubjects(subjects) {
		fmt.Fprintf(sb, "• %s — %s\n", format.Title(subject), format.Minutes(subjects[subject]))
	}
}

func writeTasks(sb *strings.Builder, tasks []parser.Task) {
	if len(tasks) == 0 {
		return
	}
	sb.WriteString("\nЗадачи:\n")
	for _, task := range tasks {
		mark := "⬜️"
		if task.Done {
			mark = "✅"
		}
		fmt.Fprintf(sb, "%s %s\n", mark, task.Text)
	}
}

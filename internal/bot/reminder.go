package bot

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/format"
	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
)

const (
	// весь список каждые два часа никто читать не будет
	maxReminderTasks = 5
	eveningHour      = 20
)

// Remind присылает напоминание. Его вызывает расписание.
func (b *Bot) Remind(ctx context.Context) error {
	if b.cfg.ChatID == 0 {
		return nil // ещё не знаем, кому писать
	}
	text, err := b.reminder(ctx)
	if err != nil {
		return fmt.Errorf("build reminder: %w", err)
	}
	if text == "" {
		return nil
	}
	return b.send(ctx, b.cfg.ChatID, text)
}

// reminder собирает текст. Пустая строка — всё сделано, и дёргать незачем.
func (b *Bot) reminder(ctx context.Context) (string, error) {
	now := b.now()
	day, err := b.store.Day(ctx, now.Format(time.DateOnly))
	if err != nil {
		return "", err
	}
	streak, err := b.stats.Streak(ctx, b.cfg.StreakSubject, now)
	if err != nil {
		return "", err
	}

	var open []parser.Task
	for _, task := range day.Tasks {
		if !task.Done {
			open = append(open, task)
		}
	}
	minutes := day.Minutes[streak.Subject]
	if len(open) == 0 && minutes > 0 {
		return "", nil
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "💬 %s\n\n", quote(now))

	if len(open) > 0 {
		fmt.Fprintf(&sb, "Осталось задач: %d из %d\n", len(open), len(day.Tasks))
		for _, task := range open[:min(len(open), maxReminderTasks)] {
			fmt.Fprintf(&sb, "⬜️ %s\n", task.Text)
		}
		if rest := len(open) - maxReminderTasks; rest > 0 {
			fmt.Fprintf(&sb, "…и ещё %d, весь список: /today\n", rest)
		}
		sb.WriteString("\n")
	}

	name := format.Title(streak.Subject)
	fmt.Fprintf(&sb, "%s сегодня: %s", name, format.Minutes(minutes))
	if minutes == 0 && now.Hour() >= eveningHour {
		sb.WriteString("\n⚠️ День заканчивается. Хватит и 15 минут")
		if streak.Days > 0 {
			fmt.Fprintf(&sb, ", чтобы не прервать серию в %s", format.Days(streak.Days))
		}
		sb.WriteString(".")
	}
	return sb.String(), nil
}

package bot

import (
	"context"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/format"
)

const (
	// весь список каждые два часа никто читать не будет
	maxReminderTasks = 3
	eveningHour      = 20
)

// Remind присылает напоминание. Его вызывает расписание.
func (b *Bot) Remind(ctx context.Context) error {
	if b.cfg.ChatID == 0 {
		return nil // ещё не знаем, кому писать
	}
	r, err := b.reminder(ctx)
	if err != nil {
		return fmt.Errorf("build reminder: %w", err)
	}
	if r.text == "" {
		return nil
	}
	return b.send(ctx, b.cfg.ChatID, r)
}

// reminder собирает сообщение. Пустой текст — всё сделано, и дёргать незачем.
func (b *Bot) reminder(ctx context.Context) (reply, error) {
	now := b.now()
	date := now.Format(time.DateOnly)
	day, err := b.store.Day(ctx, date)
	if err != nil {
		return reply{}, err
	}
	streak, err := b.stats.Streak(ctx, b.cfg.StreakSubject, now)
	if err != nil {
		return reply{}, err
	}

	open, _ := splitTasks(day.Tasks)
	minutes := day.Minutes[streak.Subject]
	if len(open) == 0 && minutes > 0 {
		return reply{}, nil
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "<blockquote>%s</blockquote>\n", html.EscapeString(quote(now)))

	var buttons [][]button
	if len(open) > 0 {
		fmt.Fprintf(&sb, "\n<b>Осталось %d из %d, начни с этого:</b>\n", len(open), len(day.Tasks))
		buttons = writeOpenTasks(&sb, date, open, maxReminderTasks)
	}

	fmt.Fprintf(&sb, "\n%s сегодня: %s", subjectName(streak.Subject), format.Minutes(minutes))
	if minutes == 0 && now.Hour() >= eveningHour {
		sb.WriteString("\n⚠️ День заканчивается. Хватит и 15 минут")
		if streak.Days > 0 {
			fmt.Fprintf(&sb, ", чтобы не прервать серию в %s", format.Days(streak.Days))
		}
		sb.WriteString(".")
	}
	return reply{
		text:    sb.String(),
		buttons: append(buttons, []button{{"Все задачи", "today"}, weekButton}),
	}, nil
}

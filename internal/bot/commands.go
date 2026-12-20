package bot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/notes"
	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
)

const (
	errorText = "Something broke, check the service log."

	help = `<b>I track your study hours from your notes</b>

Log time: <code>go 1.5h</code>, <code>french 30m</code>

/today — today's hours and tasks
/week — your week so far
/streak — day streak, any subject: <code>/streak french</code>
/remind — get a reminder right now`
)

// command про Telegram ничего не знает: текст на входе, ответ на выходе.
// Поэтому тестам не нужны ни сеть, ни токен.
func (b *Bot) command(ctx context.Context, text string, sentAt time.Time) (reply, error) {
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
		r, err := b.reminder(ctx)
		if err == nil && r.text == "" {
			r.text = "All done for today 🎉"
		}
		return r, err
	}

	if subject, minutes, ok := parser.ParseEntry(text); ok {
		return b.addTime(subject, minutes, sentAt)
	}
	return reply{text: help}, nil
}

// press отвечает на кнопку. reply заменит текст сообщения,
// notice всплывёт поверх чата на пару секунд.
func (b *Bot) press(ctx context.Context, data string) (r reply, notice string) {
	var err error
	action, rest, _ := strings.Cut(data, ":")
	switch action {
	case "today":
		r, err = b.today(ctx)
	case "week":
		r, err = b.week(ctx)
	case "done", "undo":
		date, taskID, _ := strings.Cut(rest, ":")
		r, notice, err = b.markTask(ctx, date, taskID, action == "done")
	default:
		return reply{}, "Unknown button"
	}
	if err != nil {
		slog.Error("bot button", "action", action, "error", err)
		return reply{}, errorText
	}
	return r, notice
}

func (b *Bot) today(ctx context.Context) (reply, error) {
	date := b.now().Format(time.DateOnly)
	day, err := b.store.Day(ctx, date)
	if err != nil {
		return reply{}, err
	}
	return b.day(ctx, date, day)
}

func (b *Bot) day(ctx context.Context, date string, day parser.Day) (reply, error) {
	now := b.now()
	streak, err := b.stats.Streak(ctx, b.cfg.StreakSubject, now)
	if err != nil {
		return reply{}, err
	}
	return dayView(date, date == now.Format(time.DateOnly), day, streak), nil
}

func (b *Bot) week(ctx context.Context) (reply, error) {
	week, err := b.stats.Week(ctx, b.now())
	if err != nil {
		return reply{}, err
	}
	return weekView(week), nil
}

func (b *Bot) streak(ctx context.Context, subject string) (reply, error) {
	if strings.TrimSpace(subject) == "" {
		subject = b.cfg.StreakSubject
	}
	streak, err := b.stats.Streak(ctx, subject, b.now())
	if err != nil {
		return reply{}, err
	}

	name := subjectName(streak.Subject)
	if streak.Days == 0 {
		return reply{text: name + ": no streak yet. Start today!"}, nil
	}
	return reply{text: fmt.Sprintf("🔥 <b>%s: %s in a row</b>", name, days(streak.Days))}, nil
}

// markTask ставит галочку в заметке и перерисовывает тот же день.
// Дата зашита в кнопку: под вчерашним сообщением отметится вчерашняя задача.
func (b *Bot) markTask(ctx context.Context, date, taskID string, done bool) (reply, string, error) {
	// дата станет именем файла, поэтому ничего, кроме даты, не пропускаем
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return reply{}, "Unknown button", nil
	}

	day, err := b.notes.SetTaskDone(date, taskID, done)
	if errors.Is(err, notes.ErrNoTask) {
		return reply{}, "That task is no longer in the note. Send /today", nil
	}
	if err != nil {
		return reply{}, "", err
	}

	r, err := b.day(ctx, date, day)
	if err != nil {
		return reply{}, "", err
	}
	if !done {
		return r, "Back on the list", nil
	}
	// вдруг промахнулся по кнопке
	r.buttons = append(r.buttons, []button{{"↩ Undo", taskData("undo", date, taskID)}})
	return r, "Done ✓", nil
}

func taskData(action, date, taskID string) string {
	return action + ":" + date + ":" + taskID
}

// addTime пишет в заметку, а не в базу. Базу потом обновит watcher,
// как после обычной правки в Obsidian.
func (b *Bot) addTime(subject string, minutes int, sentAt time.Time) (reply, error) {
	date := sentAt.Format(time.DateOnly)
	total, err := b.notes.AddTime(date, subject, minutes)
	switch {
	case errors.Is(err, notes.ErrBadSubject):
		return reply{text: "Didn't get the subject. Just write: <code>go 1.5h</code>"}, nil
	case errors.Is(err, notes.ErrTooMuch):
		return reply{text: "That's over 24 hours in one day. Nothing logged."}, nil
	case err != nil:
		return reply{}, err
	}

	when := "today"
	if date != b.now().Format(time.DateOnly) {
		when = shortDate(date)
	}
	return reply{
		text: fmt.Sprintf("Logged: <b>%s +%s</b>\nTotal for %s: %s",
			subjectName(subject), duration(minutes), when, duration(total)),
		buttons: [][]button{{todayButton, weekButton}},
	}, nil
}

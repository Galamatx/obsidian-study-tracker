// Package bot отвечает на команды в Telegram.
package bot

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/Galamatx/obsidian-study-tracker/internal/notes"
	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

type Config struct {
	Token         string
	ChatID        int64 // кому отвечаем, 0 — ещё не настроен
	StreakSubject string
}

type Bot struct {
	cfg   Config
	tg    *tgbot.Bot
	stats *stats.Service
	store *storage.Storage
	notes *notes.Writer
	now   func() time.Time
}

func New(cfg Config, st *stats.Service, store *storage.Storage, writer *notes.Writer, now func() time.Time) (*Bot, error) {
	b := &Bot{cfg: cfg, stats: st, store: store, notes: writer, now: now}

	tg, err := tgbot.New(cfg.Token,
		tgbot.WithDefaultHandler(b.handle),
		tgbot.WithErrorsHandler(func(err error) { slog.Error("telegram", "error", err) }),
		// Не проверяем токен при старте: иначе без интернета
		// не поднялись бы даже страница и API.
		tgbot.WithSkipGetMe(),
	)
	if err != nil {
		return nil, err
	}
	b.tg = tg
	return b, nil
}

// Run сам спрашивает у Telegram новые сообщения (long polling), пока не отменят ctx.
// Вебхук был бы быстрее, но ему нужен публичный адрес, а мы живём на ноутбуке.
func (b *Bot) Run(ctx context.Context) {
	slog.Info("telegram bot starting", "chat_id_set", b.cfg.ChatID != 0)

	// это просто подсказки в меню, без них бот тоже работает
	_, err := b.tg.SetMyCommands(ctx, &tgbot.SetMyCommandsParams{Commands: []models.BotCommand{
		{Command: "today", Description: "Часы и задачи на сегодня"},
		{Command: "week", Description: "Итоги недели"},
		{Command: "streak", Description: "Серия дней, можно с предметом: /streak french"},
		{Command: "remind", Description: "Напоминание прямо сейчас"},
	}})
	if err != nil {
		slog.Warn("set bot commands", "error", err)
	}

	b.tg.Start(ctx)
}

func (b *Bot) handle(ctx context.Context, _ *tgbot.Bot, update *models.Update) {
	// бывают и другие события: правка сообщения, вступление в чат
	if update.Message == nil || update.Message.Text == "" {
		return
	}

	chatID := update.Message.Chat.ID
	text := b.answer(ctx, chatID, update.Message.Text)
	if text == "" {
		return
	}
	if err := b.send(ctx, chatID, text); err != nil {
		slog.Error("send message", "error", err)
	}
}

func (b *Bot) send(ctx context.Context, chatID int64, text string) error {
	_, err := b.tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID: chatID,
		Text:   text,
		// в задачах бывают ссылки, большие превью под сообщением ни к чему
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: tgbot.True()},
	})
	return err
}

// answer решает, что ответить. Пустая строка — молчим.
func (b *Bot) answer(ctx context.Context, chatID int64, text string) string {
	if b.cfg.ChatID == 0 {
		// Первая настройка: данных не показываем, только подсказываем номер.
		return fmt.Sprintf("Впиши в .env строку\nTELEGRAM_CHAT_ID=%d\nи перезапусти сервис.", chatID)
	}
	if chatID != b.cfg.ChatID {
		// Бота в Telegram может найти кто угодно, а заметки личные.
		slog.Warn("message from unknown chat ignored")
		return ""
	}

	reply, err := b.command(ctx, text)
	if err != nil {
		slog.Error("bot command", "error", err)
		return "Что-то сломалось, подробности в логе сервиса."
	}
	return reply
}

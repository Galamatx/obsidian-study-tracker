// Package bot отвечает на команды в Telegram.
package bot

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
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
		// По одному за раз: иначе при двух быстрых нажатиях старый вид
		// сообщения мог бы прийти последним и затереть новый.
		tgbot.WithNotAsyncHandlers(),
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
		{Command: "today", Description: "Today's hours and tasks"},
		{Command: "week", Description: "Your week so far"},
		{Command: "streak", Description: "Day streak, any subject: /streak french"},
		{Command: "remind", Description: "Get a reminder right now"},
	}})
	if err != nil {
		slog.Warn("set bot commands", "error", err)
	}

	b.tg.Start(ctx)
}

func (b *Bot) handle(ctx context.Context, _ *tgbot.Bot, update *models.Update) {
	switch {
	case update.Message != nil && update.Message.Text != "":
		b.handleMessage(ctx, update.Message)
	case update.CallbackQuery != nil:
		b.handleButton(ctx, update.CallbackQuery)
	}
	// остальное, вроде правки сообщения, нам не нужно
}

func (b *Bot) handleMessage(ctx context.Context, msg *models.Message) {
	// Берём время самого сообщения. Если Mac спал, оно могло прийти
	// на следующий день, а часы должны попасть во вчерашнюю заметку.
	sentAt := time.Unix(int64(msg.Date), 0).In(b.now().Location())

	r := b.answer(ctx, msg.Chat.ID, msg.Text, sentAt)
	if r.text == "" {
		return
	}
	if err := b.send(ctx, msg.Chat.ID, r); err != nil {
		slog.Error("send message", "error", err)
	}
}

func (b *Bot) handleButton(ctx context.Context, query *models.CallbackQuery) {
	msg := query.Message.Message
	if msg == nil {
		// слишком старое сообщение, Telegram уже не даёт его менять
		b.answerButton(ctx, query.ID, "This message is too old, send /today")
		return
	}
	if b.cfg.ChatID == 0 || msg.Chat.ID != b.cfg.ChatID {
		return
	}

	r, notice := b.press(ctx, query.Data)
	b.answerButton(ctx, query.ID, notice)
	if r.text == "" {
		return
	}

	_, err := b.tg.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:             msg.Chat.ID,
		MessageID:          msg.ID,
		Text:               r.text,
		ParseMode:          models.ParseModeHTML,
		LinkPreviewOptions: noPreview(),
		ReplyMarkup:        r.markup(),
	})
	// нажали «Обновить», а ничего не поменялось: для Telegram это ошибка, для нас нет
	if err != nil && !strings.Contains(err.Error(), "message is not modified") {
		slog.Error("edit message", "error", err)
	}
}

// answerButton обязателен даже без текста: иначе на кнопке так и крутится ожидание.
func (b *Bot) answerButton(ctx context.Context, queryID, text string) {
	_, err := b.tg.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: queryID,
		Text:            text,
	})
	if err != nil {
		slog.Warn("answer button", "error", err)
	}
}

func (b *Bot) send(ctx context.Context, chatID int64, r reply) error {
	_, err := b.tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:             chatID,
		Text:               r.text,
		ParseMode:          models.ParseModeHTML,
		LinkPreviewOptions: noPreview(),
		ReplyMarkup:        r.markup(),
	})
	return err
}

// В задачах бывают ссылки, большие превью под сообщением ни к чему.
func noPreview() *models.LinkPreviewOptions {
	return &models.LinkPreviewOptions{IsDisabled: tgbot.True()}
}

// answer решает, что ответить. Пустой текст — молчим.
func (b *Bot) answer(ctx context.Context, chatID int64, text string, sentAt time.Time) reply {
	if b.cfg.ChatID == 0 {
		// Первая настройка: данных не показываем, только подсказываем номер.
		return reply{text: fmt.Sprintf("Add this line to .env\n<code>TELEGRAM_CHAT_ID=%d</code>\nand restart the service.", chatID)}
	}
	if chatID != b.cfg.ChatID {
		// Бота в Telegram может найти кто угодно, а заметки личные.
		slog.Warn("message from unknown chat ignored")
		return reply{}
	}

	r, err := b.command(ctx, text, sentAt)
	if err != nil {
		slog.Error("bot command", "error", err)
		return reply{text: errorText}
	}
	return r
}

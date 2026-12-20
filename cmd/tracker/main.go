package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Galamatx/obsidian-study-tracker/internal/api"
	"github.com/Galamatx/obsidian-study-tracker/internal/bot"
	"github.com/Galamatx/obsidian-study-tracker/internal/config"
	"github.com/Galamatx/obsidian-study-tracker/internal/notes"
	"github.com/Galamatx/obsidian-study-tracker/internal/scheduler"
	"github.com/Galamatx/obsidian-study-tracker/internal/server"
	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
	"github.com/Galamatx/obsidian-study-tracker/internal/watcher"
	"github.com/Galamatx/obsidian-study-tracker/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("tracker stopped with error", "error", err)
		os.Exit(1)
	}
}

// run содержит всю логику запуска. Она отделена от main, потому что
// os.Exit не выполняет defer, а возврат ошибки из run — выполняет.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	// ctx отменится по Ctrl+C (SIGINT) или docker stop (SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := storage.Open(ctx, cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open storage: %w", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			slog.Error("close storage", "error", err)
		}
	}()

	slog.Info("tracker started", "timezone", cfg.Location.String())

	// «сейчас» в поясе из настроек, одно на всех
	now := func() time.Time { return time.Now().In(cfg.Location) }
	statsService := stats.New(store)

	// Сначала всё создаём и только потом запускаем: если в настройках
	// ошибка, выйдем до того, как что-то начало работать.
	var tg *bot.Bot
	var reminders *scheduler.Scheduler
	if cfg.TelegramToken == "" {
		slog.Info("telegram bot is off, TELEGRAM_TOKEN is empty")
	} else {
		tg, err = bot.New(bot.Config{
			Token:         cfg.TelegramToken,
			ChatID:        cfg.TelegramChatID,
			StreakSubject: cfg.StreakSubject,
		}, statsService, store, notes.NewWriter(cfg.NotesDir), now)
		if err != nil {
			return fmt.Errorf("create bot: %w", err)
		}
		if cfg.Reminders != "off" {
			reminders, err = scheduler.New(cfg.Reminders, now, tg.Remind)
			if err != nil {
				return fmt.Errorf("create reminders: %w", err)
			}
		}
	}

	// Если упадёт что-то одно, например порт занят, errgroup отменит ctx
	// и остановит второе. Полуживой сервис хуже, чем честно упавший.
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		if err := watcher.New(cfg.NotesDir, store).Run(ctx); err != nil {
			return fmt.Errorf("run watcher: %w", err)
		}
		return nil
	})
	if cfg.HTTPAddr == "off" {
		slog.Info("http server is off")
	} else {
		mux := http.NewServeMux()
		api.New(statsService, store, cfg.StreakSubject, now).Register(mux)
		web.New(statsService, store, cfg.StreakSubject, now).Register(mux)
		g.Go(func() error {
			if err := server.Run(ctx, cfg.HTTPAddr, mux); err != nil {
				return fmt.Errorf("run http server: %w", err)
			}
			return nil
		})
	}
	if tg != nil {
		g.Go(func() error {
			tg.Run(ctx)
			return nil
		})
	}
	if reminders != nil {
		g.Go(func() error {
			reminders.Run(ctx)
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return err
	}

	slog.Info("tracker stopped")
	return nil
}

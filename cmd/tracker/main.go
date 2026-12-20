package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Galamatx/obsidian-study-tracker/internal/config"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
	"github.com/Galamatx/obsidian-study-tracker/internal/watcher"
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

	w := watcher.New(cfg.NotesDir, store)
	days, err := w.Scan(ctx)
	if err != nil {
		return fmt.Errorf("scan notes: %w", err)
	}
	slog.Info("notes scanned", "days", days)

	slog.Info("tracker started", "notes_dir", cfg.NotesDir, "timezone", cfg.Location.String())

	<-ctx.Done()

	slog.Info("tracker stopped")
	return nil
}

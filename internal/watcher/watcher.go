// Package watcher следит, чтобы база совпадала с заметками на диске.
package watcher

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

type Watcher struct {
	dir   string
	store *storage.Storage
}

func New(dir string, store *storage.Storage) *Watcher {
	return &Watcher{dir: dir, store: store}
}

// Scan перечитывает всю папку и возвращает, сколько дней загрузил.
func (w *Watcher) Scan(ctx context.Context) (int, error) {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return 0, fmt.Errorf("read notes dir: %w", err)
	}

	onDisk := make(map[string]bool)
	loaded := 0
	for _, entry := range entries {
		date, ok := noteDate(entry.Name())
		if !ok || entry.IsDir() {
			continue
		}
		onDisk[date] = true

		content, err := os.ReadFile(w.path(date))
		if err != nil {
			// из-за одного битого файла не бросаем остальные
			slog.Warn("skip note", "date", date, "error", err)
			continue
		}
		if err := w.store.SaveDay(ctx, date, parser.Parse(string(content))); err != nil {
			return loaded, fmt.Errorf("save %s: %w", date, err)
		}
		loaded++
	}

	if err := w.removeMissing(ctx, onDisk); err != nil {
		return loaded, err
	}
	return loaded, nil
}

// removeMissing убирает дни, чьи заметки удалили, пока сервис был выключен.
func (w *Watcher) removeMissing(ctx context.Context, onDisk map[string]bool) error {
	dates, err := w.store.Dates(ctx)
	if err != nil {
		return err
	}
	for _, date := range dates {
		if onDisk[date] {
			continue
		}
		if err := w.store.DeleteDay(ctx, date); err != nil {
			return fmt.Errorf("delete %s: %w", date, err)
		}
	}
	return nil
}

func (w *Watcher) path(date string) string {
	return filepath.Join(w.dir, date+".md")
}

// noteDate достаёт дату из имени файла. В папке могут лежать и другие
// заметки, вроде ideas.md, их просто не трогаем.
func noteDate(name string) (string, bool) {
	date, ok := strings.CutSuffix(name, ".md")
	if !ok {
		return "", false
	}
	// заодно отсеет даты, которых не бывает, вроде 2026-02-30
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return "", false
	}
	return date, true
}

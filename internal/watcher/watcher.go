// Package watcher следит, чтобы база совпадала с заметками на диске.
package watcher

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

const (
	// ждём тишины перед чтением: одно сохранение даёт сразу несколько событий
	debounce = 300 * time.Millisecond
	// подстраховка: в Docker на Mac события с примонтированной папки могут теряться
	rescanInterval = 5 * time.Minute
)

type Watcher struct {
	dir   string
	store *storage.Storage
}

func New(dir string, store *storage.Storage) *Watcher {
	return &Watcher{dir: dir, store: store}
}

// Run загружает все заметки, а потом следит за папкой, пока не отменят ctx.
func (w *Watcher) Run(ctx context.Context) error {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create fsnotify watcher: %w", err)
	}
	defer func() { _ = fsw.Close() }()

	// Следим за папкой, а не за файлами: многие редакторы при сохранении
	// подменяют файл новым, и слежение за старым молча оборвалось бы.
	if err := fsw.Add(w.dir); err != nil {
		return fmt.Errorf("watch notes dir: %w", err)
	}

	// Именно после Add. Наоборот была бы щель: правка между сканом
	// и началом слежения потерялась бы.
	days, err := w.Scan(ctx)
	if err != nil {
		return fmt.Errorf("scan notes: %w", err)
	}
	slog.Info("watching notes", "dir", w.dir, "days", days)

	return w.loop(ctx, fsw)
}

// loop крутится в одной горутине, поэтому для pending не нужен мьютекс.
func (w *Watcher) loop(ctx context.Context, fsw *fsnotify.Watcher) error {
	pending := make(map[string]bool) // даты, которые пора перечитать

	timer := time.NewTimer(debounce)
	timer.Stop() // заведём, когда придёт первое событие
	defer timer.Stop()

	rescan := time.NewTicker(rescanInterval)
	defer rescan.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil

		case event, ok := <-fsw.Events:
			if !ok {
				return errors.New("fsnotify events channel closed")
			}
			// Сменились только права, текст тот же. На Mac такое любит слать Spotlight.
			if event.Op == fsnotify.Chmod {
				continue
			}
			if date, ok := noteDate(filepath.Base(event.Name)); ok {
				pending[date] = true
				timer.Reset(debounce) // каждое новое событие отодвигает чтение
			}

		case err, ok := <-fsw.Errors:
			if !ok {
				return errors.New("fsnotify errors channel closed")
			}
			slog.Error("watch notes", "error", err)

		case <-timer.C:
			for date := range pending {
				if _, err := w.syncDay(ctx, date); err != nil {
					// не падаем: день догонит ближайший перескан
					slog.Error("sync day", "date", date, "error", err)
					continue
				}
				slog.Info("day updated", "date", date)
			}
			clear(pending)

		case <-rescan.C:
			if _, err := w.Scan(ctx); err != nil {
				slog.Error("rescan notes", "error", err)
			}
		}
	}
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

		saved, err := w.syncDay(ctx, date)
		if err != nil {
			return loaded, err
		}
		if saved {
			loaded++
		}
	}

	if err := w.removeMissing(ctx, onDisk); err != nil {
		return loaded, err
	}
	return loaded, nil
}

// syncDay приводит один день в базе к тому, что лежит на диске.
// Ошибку возвращает, только если подвела база. saved говорит, записан ли день.
func (w *Watcher) syncDay(ctx context.Context, date string) (saved bool, err error) {
	content, err := os.ReadFile(w.path(date))
	if errors.Is(err, fs.ErrNotExist) {
		// заметку удалили или переименовали
		if err := w.store.DeleteDay(ctx, date); err != nil {
			return false, fmt.Errorf("delete %s: %w", date, err)
		}
		return false, nil
	}
	if err != nil {
		// из-за одного битого файла не бросаем остальные
		slog.Warn("skip note", "date", date, "error", err)
		return false, nil
	}

	if err := w.store.SaveDay(ctx, date, parser.Parse(string(content))); err != nil {
		return false, fmt.Errorf("save %s: %w", date, err)
	}
	return true, nil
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

package watcher

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

// waitMinutes опрашивает базу, пока не увидит нужное число. Просто поспать
// секунду было бы проще, но такой тест то медленный, то случайно падает.
func waitMinutes(t *testing.T, store *storage.Storage, date string, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	got := 0
	for time.Now().Before(deadline) {
		day, err := store.Day(t.Context(), date)
		if err != nil {
			t.Fatalf("Day(%s) error = %v", date, err)
		}
		if got = day.Minutes["go"]; got == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s: go = %d minutes after 5s, want %d", date, got, want)
}

func TestRunFollowsChanges(t *testing.T) {
	w, store, dir := newTest(t)
	writeNote(t, dir, "2026-01-15.md", "Go: 1h")

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()

	// заметка, которая лежала до запуска
	waitMinutes(t, store, "2026-01-15", 60)

	// правка
	writeNote(t, dir, "2026-01-15.md", "Go: 2h")
	waitMinutes(t, store, "2026-01-15", 120)

	// новый файл
	writeNote(t, dir, "2026-01-16.md", "Go: 30m")
	waitMinutes(t, store, "2026-01-16", 30)

	// так сохраняют многие редакторы: пишут рядом и подменяют
	writeNote(t, dir, "note.tmp", "Go: 3h")
	note := filepath.Join(dir, "2026-01-15.md")
	if err := os.Rename(filepath.Join(dir, "note.tmp"), note); err != nil {
		t.Fatal(err)
	}
	waitMinutes(t, store, "2026-01-15", 180)

	// удаление
	if err := os.Remove(note); err != nil {
		t.Fatal(err)
	}
	waitMinutes(t, store, "2026-01-15", 0)

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run() error = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run() did not stop after cancel")
	}
}

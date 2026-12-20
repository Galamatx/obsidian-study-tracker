package watcher

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

func newTest(t *testing.T) (*Watcher, *storage.Storage, string) {
	t.Helper()
	// базу держим отдельно, чтобы в папке были только заметки
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	dir := t.TempDir()
	return New(dir, store), store, dir
}

func writeNote(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("write note: %v", err)
	}
}

func scan(t *testing.T, w *Watcher, want int) {
	t.Helper()
	got, err := w.Scan(t.Context())
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	if got != want {
		t.Errorf("Scan() = %d, want %d", got, want)
	}
}

func checkMinutes(t *testing.T, store *storage.Storage, date, subject string, want int) {
	t.Helper()
	day, err := store.Day(t.Context(), date)
	if err != nil {
		t.Fatalf("Day(%s) error = %v", date, err)
	}
	if got := day.Minutes[subject]; got != want {
		t.Errorf("%s %s = %d minutes, want %d", date, subject, got, want)
	}
}

func TestNoteDate(t *testing.T) {
	tests := []struct {
		name   string
		want   string
		wantOK bool
	}{
		{"2026-01-15.md", "2026-01-15", true},
		{"2026-02-30.md", "", false},
		{"2026-1-5.md", "", false},
		{"2026-01-15.txt", "", false},
		{"2026-01-15 copy.md", "", false},
		{"ideas.md", "", false},
		{".md", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := noteDate(tt.name)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("noteDate(%q) = %q, %v, want %q, %v", tt.name, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestScanLoadsOnlyDailyNotes(t *testing.T) {
	w, store, dir := newTest(t)
	writeNote(t, dir, "2026-01-15.md", "Go: 2h")
	writeNote(t, dir, "2026-01-16.md", "French: 30m")
	writeNote(t, dir, "ideas.md", "Go: 5h")
	if err := os.Mkdir(filepath.Join(dir, "2026-01-17.md"), 0o755); err != nil {
		t.Fatal(err)
	}

	scan(t, w, 2)

	checkMinutes(t, store, "2026-01-15", "go", 120)
	checkMinutes(t, store, "2026-01-16", "french", 30)
}

func TestRescanPicksUpChanges(t *testing.T) {
	w, store, dir := newTest(t)
	writeNote(t, dir, "2026-01-15.md", "Go: 2h")
	writeNote(t, dir, "2026-01-16.md", "Go: 1h")
	scan(t, w, 2)

	writeNote(t, dir, "2026-01-15.md", "Go: 3h")
	if err := os.Remove(filepath.Join(dir, "2026-01-16.md")); err != nil {
		t.Fatal(err)
	}
	scan(t, w, 1)

	checkMinutes(t, store, "2026-01-15", "go", 180)
	dates, err := store.Dates(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"2026-01-15"}; !slices.Equal(dates, want) {
		t.Errorf("Dates() = %v, want %v", dates, want)
	}
}

// Файл есть, но не читается: остальные загружаем, а его старые данные не теряем.
func TestScanSkipsUnreadableNote(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root читает файлы и без прав")
	}
	w, store, dir := newTest(t)
	writeNote(t, dir, "2026-01-15.md", "Go: 2h")
	writeNote(t, dir, "2026-01-16.md", "Go: 1h")
	scan(t, w, 2)

	if err := os.Chmod(filepath.Join(dir, "2026-01-15.md"), 0); err != nil {
		t.Fatal(err)
	}
	scan(t, w, 1)

	checkMinutes(t, store, "2026-01-15", "go", 120)
	checkMinutes(t, store, "2026-01-16", "go", 60)
}

func TestScanMissingDir(t *testing.T) {
	w, _, dir := newTest(t)
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Scan(t.Context()); err == nil {
		t.Fatal("Scan() error = nil, want error")
	}
}

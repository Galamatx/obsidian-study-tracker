package notes

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
)

func TestAddHours(t *testing.T) {
	tests := []struct {
		name    string
		content string
		subject string
		minutes int
		want    string
	}{
		{"zero becomes hours", "---\ngo_hours: 0\n---\nтекст\n", "go", 120, "---\ngo_hours: 2\n---\nтекст\n"},
		{"adds to existing", "---\ngo_hours: 2\n---\n", "go", 30, "---\ngo_hours: 2.5\n---\n"},
		{"empty value", "---\ngo_hours:\n---\n", "go", 60, "---\ngo_hours: 1\n---\n"},
		{"other lines are kept", "---\ndate: 2026-01-15\ngo_hours: 1\nfrench_hours: 1\n---\n- [ ] Go: 2h\n", "french", 45,
			"---\ndate: 2026-01-15\ngo_hours: 1\nfrench_hours: 1.75\n---\n- [ ] Go: 2h\n"},
		{"new subject", "---\ngo_hours: 1\n---\n", "System Design", 60, "---\ngo_hours: 1\nsystem_design_hours: 1\n---\n"},
		{"no properties", "# Заметка\n", "go", 60, "---\ngo_hours: 1\n---\n# Заметка\n"},
		{"empty note", "", "go", 60, "---\ngo_hours: 1\n---\n"},
		{"same key in text is ignored", "---\na: b\n---\ngo_hours: 5\n", "go", 60, "---\na: b\ngo_hours: 1\n---\ngo_hours: 5\n"},
		{"line that is not closed properties", "---\nтекст\n", "go", 60, "---\ngo_hours: 1\n---\n---\nтекст\n"},
		{"windows line endings", "---\r\ngo_hours: 0\r\n---\r\n", "go", 60, "---\r\ngo_hours: 1\r\n---\r\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := addHours(tt.content, tt.subject, tt.minutes)
			if err != nil {
				t.Fatalf("addHours() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("addHours() = %q\nwant %q", got, tt.want)
			}
		})
	}
}

// Любое число минут должно пережить перевод в часы и обратно.
func TestHoursKeepEveryMinute(t *testing.T) {
	for minutes := 1; minutes <= maxMinutes; minutes++ {
		line, err := hoursLine("go_hours", minutes)
		if err != nil {
			t.Fatal(err)
		}
		if got := parser.Parse(line).Minutes["go"]; got != minutes {
			t.Fatalf("%q = %d minutes, want %d", line, got, minutes)
		}
	}
}

func TestAddTimeErrorsKeepNote(t *testing.T) {
	const note = "---\ngo_hours: 23\nmath_hours: много\n---\n"
	tests := []struct {
		name    string
		subject string
		want    error // nil — подойдёт любая ошибка
	}{
		{"more than a day", "go", ErrTooMuch},
		{"bad subject", "go: [x]", ErrBadSubject},
		{"strange old value", "math", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "2026-01-15.md")
			if err := os.WriteFile(path, []byte(note), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := NewWriter(dir).AddTime("2026-01-15", tt.subject, 120)
			if err == nil || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Errorf("AddTime() error = %v, want %v", err, tt.want)
			}
			if got, _ := os.ReadFile(path); string(got) != note {
				t.Errorf("note changed: %q", got)
			}
		})
	}
}

// Сообщения могут прийти одновременно. Без мьютекса часть часов потерялась бы.
func TestAddTimeConcurrently(t *testing.T) {
	dir := t.TempDir()
	w := NewWriter(dir)

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := w.AddTime("2026-01-15", "go", 3); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	got, err := os.ReadFile(filepath.Join(dir, "2026-01-15.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "---\ngo_hours: 1\n---\n"; string(got) != want {
		t.Errorf("note = %q, want %q", got, want)
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Errorf("%d files in folder, want 1: temp files left", len(files))
	}
}

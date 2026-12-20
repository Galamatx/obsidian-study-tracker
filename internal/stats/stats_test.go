package stats

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

// newTest создаёт базу из заметок: дата -> текст.
func newTest(t *testing.T, notes map[string]string) *Service {
	t.Helper()
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	for date, text := range notes {
		if err := store.SaveDay(t.Context(), date, parser.Parse(text)); err != nil {
			t.Fatalf("save %s: %v", date, err)
		}
	}
	return New(store)
}

func parseDate(t *testing.T, s string) time.Time {
	t.Helper()
	date, err := time.Parse(time.DateOnly, s)
	if err != nil {
		t.Fatal(err)
	}
	return date
}

func TestDay(t *testing.T) {
	s := newTest(t, map[string]string{
		"2026-01-14": "Go: 5h",
		"2026-01-15": "Go: 2h\nFrench: 30m",
	})

	got, err := s.Day(t.Context(), parseDate(t, "2026-01-15"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Date != "2026-01-15" || got.Total != 150 {
		t.Errorf("Day() = %+v, want 2026-01-15 with total 150", got)
	}
	if want := map[string]int{"go": 120, "french": 30}; !maps.Equal(got.Subjects, want) {
		t.Errorf("Subjects = %v, want %v", got.Subjects, want)
	}
}

func TestWeek(t *testing.T) {
	// 2026-01-12 — понедельник, 2026-01-18 — воскресенье
	s := newTest(t, map[string]string{
		"2026-01-11": "Go: 10h", // прошлая неделя
		"2026-01-12": "Go: 1h",
		"2026-01-15": "Go: 2h\nFrench: 30m",
		"2026-01-18": "French: 1h",
		"2026-01-19": "Go: 10h", // следующая
	})

	// с какого дня недели ни спроси, неделя та же
	for _, date := range []string{"2026-01-12", "2026-01-15", "2026-01-18"} {
		t.Run(date, func(t *testing.T) {
			got, err := s.Week(t.Context(), parseDate(t, date))
			if err != nil {
				t.Fatal(err)
			}
			if got.From != "2026-01-12" || got.To != "2026-01-18" {
				t.Errorf("week = %s..%s, want 2026-01-12..2026-01-18", got.From, got.To)
			}
			if got.Total != 270 {
				t.Errorf("Total = %d, want 270", got.Total)
			}
			if want := map[string]int{"go": 180, "french": 90}; !maps.Equal(got.Subjects, want) {
				t.Errorf("Subjects = %v, want %v", got.Subjects, want)
			}
			if len(got.Days) != 7 {
				t.Fatalf("len(Days) = %d, want 7", len(got.Days))
			}
			if day := got.Days[1]; day.Date != "2026-01-13" || day.Total != 0 {
				t.Errorf("Days[1] = %+v, want empty 2026-01-13", day)
			}
		})
	}
}

func TestStreak(t *testing.T) {
	const today = "2026-03-02"

	tests := []struct {
		name    string
		subject string
		notes   map[string]string
		want    int
	}{
		{"no notes", "go", nil, 0},
		{"only today", "go", map[string]string{"2026-03-02": "Go: 1h"}, 1},
		{"today is not over yet", "go", map[string]string{
			"2026-02-28": "Go: 1h", "2026-03-01": "Go: 1h",
		}, 2},
		{"across month border", "go", map[string]string{
			"2026-02-28": "Go: 1h", "2026-03-01": "Go: 1h", "2026-03-02": "Go: 5m",
		}, 3},
		{"gap stops the streak", "go", map[string]string{
			"2026-02-27": "Go: 1h", "2026-03-01": "Go: 1h", "2026-03-02": "Go: 1h",
		}, 2},
		{"yesterday missed", "go", map[string]string{"2026-02-28": "Go: 1h"}, 0},
		{"other subject does not count", "go", map[string]string{
			"2026-03-01": "French: 1h", "2026-03-02": "Go: 1h",
		}, 1},
		{"any subject works", " French ", map[string]string{
			"2026-03-01": "French: 1h", "2026-03-02": "french: 1h",
		}, 2},
		{"future is ignored", "go", map[string]string{"2026-03-03": "Go: 1h"}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTest(t, tt.notes)
			got, err := s.Streak(t.Context(), tt.subject, parseDate(t, today))
			if err != nil {
				t.Fatal(err)
			}
			if got.Days != tt.want {
				t.Errorf("Streak() = %d, want %d", got.Days, tt.want)
			}
		})
	}
}

// Один и тот же момент — разные даты в разных поясах.
func TestDayUsesTimezoneOfArgument(t *testing.T) {
	s := newTest(t, nil)
	moment := time.Date(2026, 1, 15, 22, 0, 0, 0, time.UTC)

	got, err := s.Day(t.Context(), moment.In(time.FixedZone("UTC+5", 5*60*60)))
	if err != nil {
		t.Fatal(err)
	}
	if got.Date != "2026-01-16" {
		t.Errorf("Date = %s, want 2026-01-16", got.Date)
	}
}

func TestTopSubjects(t *testing.T) {
	got := TopSubjects(map[string]int{"french": 30, "go": 120, "algorithms": 30})
	if want := []string{"go", "algorithms", "french"}; !slices.Equal(got, want) {
		t.Errorf("TopSubjects() = %v, want %v", got, want)
	}
}

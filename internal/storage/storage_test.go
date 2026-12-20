package storage

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
)

const date = "2026-01-15"

var sampleDay = parser.Day{
	Minutes: map[string]int{"go": 120, "french": 30},
	Tasks: []parser.Task{
		{Text: "Прочитать главу", Done: true},
		{Text: "Написать парсер"},
	},
}

var emptyDay = parser.Day{Minutes: map[string]int{}}

// База настоящая, просто во временной папке: так проверяется и сам SQL.
func openTest(t *testing.T, path string) *Storage {
	t.Helper()
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func newTest(t *testing.T) *Storage {
	t.Helper()
	return openTest(t, filepath.Join(t.TempDir(), "test.db"))
}

func save(t *testing.T, s *Storage, date string, day parser.Day) {
	t.Helper()
	if err := s.SaveDay(t.Context(), date, day); err != nil {
		t.Fatalf("SaveDay(%s) error = %v", date, err)
	}
}

func checkDay(t *testing.T, s *Storage, date string, want parser.Day) {
	t.Helper()
	got, err := s.Day(t.Context(), date)
	if err != nil {
		t.Fatalf("Day(%s) error = %v", date, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Day(%s) = %+v, want %+v", date, got, want)
	}
}

func TestSaveAndGetDay(t *testing.T) {
	s := newTest(t)
	save(t, s, date, sampleDay)
	checkDay(t, s, date, sampleDay)
}

func TestMissingDayIsEmpty(t *testing.T) {
	checkDay(t, newTest(t), date, emptyDay)
}

func TestSaveDayReplacesOldData(t *testing.T) {
	s := newTest(t)
	other := "2026-01-16"
	save(t, s, date, sampleDay)
	save(t, s, other, sampleDay)

	updated := parser.Day{
		Minutes: map[string]int{"go": 60},
		Tasks:   []parser.Task{{Text: "Новая задача"}},
	}
	save(t, s, date, updated)

	checkDay(t, s, date, updated)
	checkDay(t, s, other, sampleDay) // соседний день не задели
}

func TestSaveDayRollsBackOnError(t *testing.T) {
	s := newTest(t)
	save(t, s, date, sampleDay)

	// минус не пройдёт CHECK, но к этому моменту старый день уже удалён
	bad := parser.Day{Minutes: map[string]int{"go": -1}}
	if err := s.SaveDay(t.Context(), date, bad); err == nil {
		t.Fatal("SaveDay() error = nil, want error")
	}

	checkDay(t, s, date, sampleDay)
}

func TestDeleteDay(t *testing.T) {
	s := newTest(t)
	save(t, s, date, sampleDay)

	if err := s.DeleteDay(t.Context(), date); err != nil {
		t.Fatalf("DeleteDay() error = %v", err)
	}
	checkDay(t, s, date, emptyDay)
}

// Второй запуск не должен пытаться создать таблицы ещё раз.
func TestReopenKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")

	first := openTest(t, path)
	save(t, first, date, sampleDay)
	if err := first.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	checkDay(t, openTest(t, path), date, sampleDay)
}

package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

// «Сегодня» здесь всегда четверг, 15 января 2026.
func newTest(t *testing.T, notes map[string]string) (http.Handler, *storage.Storage) {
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

	now := func() time.Time { return time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC) }
	mux := http.NewServeMux()
	New(stats.New(store), store, "go", now).Register(mux)
	return mux, store
}

func get(h http.Handler, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}

func TestPage(t *testing.T) {
	h, _ := newTest(t, map[string]string{
		"2026-01-14": "Go: 1h",
		"2026-01-15": "Go: 1.5h\n- [ ] Написать тесты",
	})

	tests := []struct {
		name string
		url  string
		code int
		want []string
	}{
		{"current week", "/", 200, []string{"2 ч 30 мин", "1 ч 30 мин", "Написать тесты", "/?date=2026-01-08"}},
		{"empty week", "/?date=2025-06-01", 200, []string{"записей нет", "Текущая неделя"}},
		{"bad date", "/?date=oops", 400, []string{"2026-01-15"}},
		{"unknown page", "/nope", 404, nil},
		{"chart.js", "/static/chart.umd.js", 200, []string{"Chart.js"}},
		{"styles", "/static/style.css", 200, []string{"--series-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(h, tt.url)
			if rec.Code != tt.code {
				t.Errorf("status = %d, want %d", rec.Code, tt.code)
			}
			for _, want := range tt.want {
				if !strings.Contains(rec.Body.String(), want) {
					t.Errorf("body does not contain %q", want)
				}
			}
		})
	}
}

// Текст заметки не должен превратиться в код на странице:
// ни в обычном HTML, ни внутри <script>, куда уходят названия предметов.
func TestNoteTextIsEscaped(t *testing.T) {
	h, _ := newTest(t, map[string]string{
		"2026-01-15": "- [ ] <script>alert(1)</script>\n</script><script>alert(2)</script>: 1h",
	})
	body := get(h, "/").Body.String()
	for _, bad := range []string{"<script>alert(1)", "<script>alert(2)"} {
		if strings.Contains(body, bad) {
			t.Errorf("page contains unescaped %q", bad)
		}
	}
}

func TestDatabaseError(t *testing.T) {
	h, store := newTest(t, nil)
	_ = store.Close()
	if rec := get(h, "/"); rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestBuildChartFoldsExtraSubjects(t *testing.T) {
	// девять предметов: s1 — 1 минута, s9 — 9 минут
	week := stats.Week{Subjects: map[string]int{}}
	day := stats.Day{Date: "2026-01-12", Subjects: map[string]int{}}
	for i := 1; i <= 9; i++ {
		name := fmt.Sprintf("s%d", i)
		week.Subjects[name] = i
		day.Subjects[name] = i
	}
	week.Days = []stats.Day{day}

	got := buildChart(week)

	var names []string
	for _, s := range got.Series {
		names = append(names, s.Name)
	}
	want := []string{"S9", "S8", "S7", "S6", "S5", "S4", "S3", "Другое"}
	if !slices.Equal(names, want) {
		t.Errorf("series = %v, want %v", names, want)
	}
	if last := got.Series[len(got.Series)-1]; last.Minutes[0] != 3 { // 1 + 2
		t.Errorf("other = %d minutes, want 3", last.Minutes[0])
	}
}

func TestFormatMinutes(t *testing.T) {
	for minutes, want := range map[int]string{0: "0 мин", 45: "45 мин", 120: "2 ч", 90: "1 ч 30 мин"} {
		if got := formatMinutes(minutes); got != want {
			t.Errorf("formatMinutes(%d) = %q, want %q", minutes, got, want)
		}
	}
}

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{"go": "Go", "математика": "Математика", "": ""} {
		if got := title(in); got != want {
			t.Errorf("title(%q) = %q, want %q", in, got, want)
		}
	}
}

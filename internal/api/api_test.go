package api

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

// Для тестов «сегодня» всегда четверг, 15 января 2026.
func newTest(t *testing.T, notes map[string]string) (*Server, *storage.Storage) {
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

	s := New(stats.New(store), store, time.UTC, "go")
	s.now = func() time.Time { return time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC) }
	return s, store
}

func request(s *Server, method, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(method, url, nil))
	return rec
}

func TestEndpoints(t *testing.T) {
	s, _ := newTest(t, map[string]string{
		"2026-01-13": "French: 1h",
		"2026-01-14": "Go: 1h\nFrench: 1h",
		"2026-01-15": "Go: 2h\n- [x] Прочитать главу\n- [ ] Написать тесты",
	})

	// Сравниваем JSON целиком: так видно, если поле вдруг переименуют.
	tests := []struct {
		name string
		url  string
		code int
		want string
	}{
		{"today by default", "/stats/day", 200,
			`{"date":"2026-01-15","total_minutes":120,"subjects":{"go":120}}`},
		{"chosen day", "/stats/day?date=2026-01-14", 200,
			`{"date":"2026-01-14","total_minutes":120,"subjects":{"french":60,"go":60}}`},
		{"empty day", "/stats/day?date=2025-01-01", 200,
			`{"date":"2025-01-01","total_minutes":0,"subjects":{}}`},
		{"bad date", "/stats/day?date=15.01.2026", 400,
			`{"error":"date must look like 2026-01-15"}`},
		{"week", "/stats/week", 200,
			`{"from":"2026-01-12","to":"2026-01-18","total_minutes":300,"subjects":{"french":120,"go":180},"days":[` +
				`{"date":"2026-01-12","total_minutes":0,"subjects":{}},` +
				`{"date":"2026-01-13","total_minutes":60,"subjects":{"french":60}},` +
				`{"date":"2026-01-14","total_minutes":120,"subjects":{"french":60,"go":60}},` +
				`{"date":"2026-01-15","total_minutes":120,"subjects":{"go":120}},` +
				`{"date":"2026-01-16","total_minutes":0,"subjects":{}},` +
				`{"date":"2026-01-17","total_minutes":0,"subjects":{}},` +
				`{"date":"2026-01-18","total_minutes":0,"subjects":{}}]}`},
		{"week with bad date", "/stats/week?date=oops", 400,
			`{"error":"date must look like 2026-01-15"}`},
		{"default streak", "/streak", 200, `{"subject":"go","days":2}`},
		{"streak for any subject", "/streak?subject=French", 200, `{"subject":"french","days":2}`},
		{"unknown subject", "/streak?subject=piano", 200, `{"subject":"piano","days":0}`},
		{"tasks", "/tasks/today", 200,
			`{"date":"2026-01-15","tasks":[{"text":"Прочитать главу","done":true},{"text":"Написать тесты","done":false}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(s, http.MethodGet, tt.url)
			if rec.Code != tt.code {
				t.Errorf("status = %d, want %d", rec.Code, tt.code)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.want {
				t.Errorf("body = %s\nwant   %s", got, tt.want)
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
		})
	}
}

func TestNoTasksIsEmptyArray(t *testing.T) {
	s, _ := newTest(t, nil)
	want := `{"date":"2026-01-15","tasks":[]}`
	if got := strings.TrimSpace(request(s, http.MethodGet, "/tasks/today").Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestWrongMethod(t *testing.T) {
	s, _ := newTest(t, nil)
	if rec := request(s, http.MethodPost, "/streak"); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestDatabaseErrorIsHidden(t *testing.T) {
	s, store := newTest(t, nil)
	_ = store.Close() // ломаем базу нарочно

	for _, url := range []string{"/stats/day", "/stats/week", "/streak", "/tasks/today"} {
		rec := request(s, http.MethodGet, url)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: status = %d, want 500", url, rec.Code)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != `{"error":"internal error"}` {
			t.Errorf("%s: body = %s", url, got)
		}
	}
}

func TestRunStopsOnCancel(t *testing.T) {
	s, _ := newTest(t, nil)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx, "127.0.0.1:0") }() // 0 — любой свободный порт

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

func TestRunFailsIfPortIsBusy(t *testing.T) {
	s, _ := newTest(t, nil)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	if err := s.Run(t.Context(), listener.Addr().String()); err == nil {
		t.Fatal("Run() error = nil, want error")
	}
}

// Package web рисует страницу с графиком недели.
package web

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/format"
	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

//go:embed page.html static
var files embed.FS

// Шаблон вшит в бинарник, так что Must упадёт разве что у разработчика,
// на первом же запуске тестов.
var page = template.Must(template.New("page.html").Funcs(template.FuncMap{
	"duration": format.Minutes,
	"title":    format.Title,
}).ParseFS(files, "page.html"))

type Server struct {
	stats         *stats.Service
	store         *storage.Storage
	streakSubject string
	now           func() time.Time
}

func New(st *stats.Service, store *storage.Storage, streakSubject string, now func() time.Time) *Server {
	return &Server{stats: st, store: store, streakSubject: streakSubject, now: now}
}

func (s *Server) Register(mux *http.ServeMux) {
	// {$} — только сам "/". Без него сюда попадали бы все неизвестные адреса.
	mux.HandleFunc("GET /{$}", s.handlePage)
	mux.Handle("GET /static/", http.FileServerFS(files))
}

// pageData — всё, что нужно шаблону.
type pageData struct {
	Week      stats.Week
	Today     stats.Day
	Streak    stats.Streak
	Tasks     []parser.Task
	Chart     chart
	PrevWeek  string
	NextWeek  string
	IsCurrent bool // открыта текущая неделя
}

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	date := s.now()
	if value := r.URL.Query().Get("date"); value != "" {
		var err error
		if date, err = time.Parse(time.DateOnly, value); err != nil {
			http.Error(w, "Дата должна быть вида 2026-01-15", http.StatusBadRequest)
			return
		}
	}

	data, err := s.load(r.Context(), date)
	if err != nil {
		writeError(w, err)
		return
	}

	// Сначала рисуем в память. Если шаблон сломается на середине,
	// ещё можно честно ответить 500, а не отдать полстраницы.
	var buf bytes.Buffer
	if err := page.Execute(&buf, data); err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := buf.WriteTo(w); err != nil {
		slog.Warn("write page", "error", err)
	}
}

func (s *Server) load(ctx context.Context, date time.Time) (pageData, error) {
	now := s.now()
	today := now.Format(time.DateOnly)

	week, err := s.stats.Week(ctx, date)
	if err != nil {
		return pageData{}, fmt.Errorf("week: %w", err)
	}
	todayStats, err := s.stats.Day(ctx, now)
	if err != nil {
		return pageData{}, fmt.Errorf("today: %w", err)
	}
	streak, err := s.stats.Streak(ctx, s.streakSubject, now)
	if err != nil {
		return pageData{}, fmt.Errorf("streak: %w", err)
	}
	day, err := s.store.Day(ctx, today)
	if err != nil {
		return pageData{}, fmt.Errorf("tasks: %w", err)
	}

	return pageData{
		Week:      week,
		Today:     todayStats,
		Streak:    streak,
		Tasks:     day.Tasks,
		Chart:     buildChart(week),
		PrevWeek:  date.AddDate(0, 0, -7).Format(time.DateOnly),
		NextWeek:  date.AddDate(0, 0, 7).Format(time.DateOnly),
		IsCurrent: week.From <= today && today <= week.To,
	}, nil
}

func writeError(w http.ResponseWriter, err error) {
	slog.Error("render page", "error", err)
	http.Error(w, "Что-то сломалось, подробности в логе сервиса", http.StatusInternalServerError)
}

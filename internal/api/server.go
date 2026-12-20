// Package api отдаёт статистику по HTTP в JSON.
package api

import (
	"net/http"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

type Server struct {
	stats         *stats.Service
	store         *storage.Storage
	streakSubject string
	now           func() time.Time // приходит снаружи, чтобы в тестах «сегодня» не менялось
}

func New(st *stats.Service, store *storage.Storage, streakSubject string, now func() time.Time) *Server {
	return &Server{stats: st, store: store, streakSubject: streakSubject, now: now}
}

// Register добавляет маршруты в общий mux. Метод прямо в шаблоне умеет
// net/http с Go 1.22: на POST сюда он сам ответит 405.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /stats/day", s.handleDay)
	mux.HandleFunc("GET /stats/week", s.handleWeek)
	mux.HandleFunc("GET /streak", s.handleStreak)
	mux.HandleFunc("GET /tasks/today", s.handleTasksToday)
}

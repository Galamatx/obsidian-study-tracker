// Package api отдаёт статистику по HTTP в JSON.
package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

const shutdownTimeout = 5 * time.Second

type Server struct {
	stats         *stats.Service
	store         *storage.Storage
	streakSubject string
	now           func() time.Time // в тестах подменяем, чтобы «сегодня» не менялось
}

func New(st *stats.Service, store *storage.Storage, loc *time.Location, streakSubject string) *Server {
	return &Server{
		stats:         st,
		store:         store,
		streakSubject: streakSubject,
		now:           func() time.Time { return time.Now().In(loc) },
	}
}

// Handler собирает маршруты. Метод прямо в шаблоне умеет net/http с Go 1.22:
// на POST сюда он сам ответит 405.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /stats/day", s.handleDay)
	mux.HandleFunc("GET /stats/week", s.handleWeek)
	mux.HandleFunc("GET /streak", s.handleStreak)
	mux.HandleFunc("GET /tasks/today", s.handleTasksToday)
	return mux
}

// Run держит сервер, пока не отменят ctx, а потом даёт запросам договорить.
func (s *Server) Run(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:    addr,
		Handler: s.Handler(),
		// чтобы медленный клиент не держал соединение вечно
		ReadHeaderTimeout: 5 * time.Second,
	}

	// буфер, чтобы горутина не зависла, если её ответ уже никто не ждёт
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	slog.Info("http server starting", "addr", addr)

	select {
	case err := <-serveErr:
		// сюда попадаем, если сервер не поднялся, например порт занят
		return err
	case <-ctx.Done():
	}

	// ctx уже отменён, с ним Shutdown сдался бы сразу. Поэтому берём новый.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	// после Shutdown это нормальный ответ, а не ошибка
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

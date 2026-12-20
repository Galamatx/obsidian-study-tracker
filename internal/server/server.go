// Package server запускает HTTP-сервер и аккуратно его останавливает.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

const shutdownTimeout = 5 * time.Second

// Run держит сервер, пока не отменят ctx, а потом даёт запросам договорить.
func Run(ctx context.Context, addr string, handler http.Handler) error {
	srv := &http.Server{
		Addr:    addr,
		Handler: handler,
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

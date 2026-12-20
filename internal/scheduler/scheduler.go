// Package scheduler запускает задачу по расписанию в формате cron.
package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"
)

const (
	checkInterval = 30 * time.Second
	// проспали больше часа — уже неактуально, ждём следующего раза
	maxDelay = time.Hour
)

type Job func(ctx context.Context) error

type Scheduler struct {
	schedule cron.Schedule
	job      Job
	now      func() time.Time
	next     time.Time
}

// New разбирает расписание, например "0 9 * * *" — каждый день в 9:00.
func New(spec string, now func() time.Time, job Job) (*Scheduler, error) {
	schedule, err := cron.ParseStandard(spec)
	if err != nil {
		return nil, fmt.Errorf("parse schedule %q: %w", spec, err)
	}
	s := &Scheduler{schedule: schedule, job: job, now: now}
	s.next = schedule.Next(s.wallClock())
	return s, nil
}

// Run смотрит на часы каждые полминуты. Из cron берём только разбор расписания:
// его собственный таймер ставится сразу на часы вперёд, а пока Mac спит,
// таймеры стоят, и напоминание пришло бы с опозданием на весь сон.
func (s *Scheduler) Run(ctx context.Context) {
	slog.Info("scheduler started", "next", s.next.Format(time.DateTime))
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tick(ctx)
		}
	}
}

func (s *Scheduler) tick(ctx context.Context) {
	now := s.wallClock()
	if now.Before(s.next) {
		return
	}

	// Пока Mac спал, могло пройти несколько запусков. Берём последний из них,
	// остальные уже не нужны.
	for n := s.schedule.Next(s.next); !n.After(now); n = s.schedule.Next(n) {
		s.next = n
	}

	if delay := now.Sub(s.next); delay > maxDelay {
		slog.Info("scheduled job skipped, too late", "planned", s.next.Format(time.DateTime))
	} else if err := s.job(ctx); err != nil {
		// next не двигаем, поэтому через полминуты попробуем ещё раз.
		// Выручает, когда Mac только проснулся, а Wi-Fi ещё нет.
		slog.Warn("scheduled job failed", "error", err)
		return
	}
	s.next = s.schedule.Next(now)
}

// wallClock убирает из времени монотонные часы (для этого Round(0)).
// Они во сне стоят, а нам нужно то, что показывают часы на стене.
func (s *Scheduler) wallClock() time.Time {
	return s.now().Round(0)
}

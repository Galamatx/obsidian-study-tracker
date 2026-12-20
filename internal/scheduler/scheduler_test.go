package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"
)

// clock — часы, которые переводим руками, чтобы не ждать по-настоящему.
type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func (c *clock) set(hour, minute int) {
	c.t = time.Date(2026, 1, 15, hour, minute, 0, 0, time.UTC)
}

func TestTick(t *testing.T) {
	c := &clock{}
	c.set(6, 30)
	runs := 0
	var jobErr error
	s, err := New("0 7-21/2 * * *", c.now, func(context.Context) error {
		runs++
		return jobErr
	})
	if err != nil {
		t.Fatal(err)
	}

	steps := []struct {
		name         string
		hour, minute int
		err          error
		wantRuns     int
	}{
		{"too early", 6, 59, nil, 0},
		{"first run", 7, 0, nil, 1},
		{"not twice", 7, 1, nil, 1},
		{"no run at even hour", 8, 0, nil, 1},
		{"no network", 9, 0, errors.New("no network"), 2},
		{"retry", 9, 1, nil, 3},
		{"retry worked", 9, 2, nil, 3},
		{"woke up a bit late", 11, 40, nil, 4},
		{"slept through 13 and 15", 16, 30, nil, 4},
		{"back on schedule", 17, 0, nil, 5},
		{"slept through 19, but 21 is on time", 21, 5, nil, 6},
		{"quiet at night", 23, 0, nil, 6},
	}
	for _, step := range steps {
		c.set(step.hour, step.minute)
		jobErr = step.err
		s.tick(t.Context())
		if runs != step.wantRuns {
			t.Fatalf("%s: runs = %d, want %d", step.name, runs, step.wantRuns)
		}
	}
}

func TestBadSchedule(t *testing.T) {
	if _, err := New("every morning", time.Now, nil); err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

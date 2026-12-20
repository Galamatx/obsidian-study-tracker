package bot

import (
	"strings"
	"testing"
	"time"
)

func TestReminder(t *testing.T) {
	const manyTasks = "- [x] a\n- [ ] b\n- [ ] c\n- [ ] d\n- [ ] e\n- [ ] f\n- [ ] g\n"

	tests := []struct {
		name  string
		hour  int
		today string
		want  []string
		not   []string
	}{
		{"morning", 7, manyTasks,
			[]string{"<blockquote>", "6 of 7 left", "\n3. d", "and 3 more", "Go today: 0m"},
			[]string{". a", ". e", "The day's almost over"}},
		{"tasks left, go done", 21, "Go: 1h\n- [ ] b",
			[]string{"1 of 1 left", "Go today: 1h"},
			[]string{"The day's almost over", "more"}},
		{"evening without go", 21, "- [x] a",
			[]string{"Go today: 0m", "keep your streak alive: 2 days"},
			[]string{"left, start here"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, _ := newTest(t, owner, map[string]string{
				"2026-01-13": "Go: 1h", "2026-01-14": "Go: 1h", "2026-01-15": tt.today,
			})
			b.now = func() time.Time { return time.Date(2026, 1, 15, tt.hour, 0, 0, 0, time.UTC) }

			r, err := b.reminder(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			got := r.text
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("no %q in:\n%s", want, got)
				}
			}
			for _, not := range tt.not {
				if strings.Contains(got, not) {
					t.Errorf("unexpected %q in:\n%s", not, got)
				}
			}
		})
	}
}

func TestNoReminderWhenAllDone(t *testing.T) {
	b, _ := newTest(t, owner, map[string]string{"2026-01-15": "Go: 1h\n- [x] a"})
	got, err := b.reminder(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got.text != "" {
		t.Errorf("reminder = %q, want empty", got.text)
	}
}

func TestQuotesDoNotRepeatDuringDay(t *testing.T) {
	seen := make(map[string]bool)
	for hour := 7; hour <= 21; hour += 2 {
		q := quote(time.Date(2026, 1, 15, hour, 0, 0, 0, time.UTC))
		if seen[q] {
			t.Errorf("quote repeats at %d:00: %s", hour, q)
		}
		seen[q] = true
	}
}

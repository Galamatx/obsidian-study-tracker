package bot

import "testing"

func TestDuration(t *testing.T) {
	for minutes, want := range map[int]string{0: "0m", 45: "45m", 120: "2h", 90: "1h 30m"} {
		if got := duration(minutes); got != want {
			t.Errorf("duration(%d) = %q, want %q", minutes, got, want)
		}
	}
}

func TestDays(t *testing.T) {
	for n, want := range map[int]string{0: "0 days", 1: "1 day", 2: "2 days", 21: "21 days"} {
		if got := days(n); got != want {
			t.Errorf("days(%d) = %q, want %q", n, got, want)
		}
	}
}

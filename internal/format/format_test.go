package format

import "testing"

func TestMinutes(t *testing.T) {
	for minutes, want := range map[int]string{0: "0 мин", 45: "45 мин", 120: "2 ч", 90: "1 ч 30 мин"} {
		if got := Minutes(minutes); got != want {
			t.Errorf("Minutes(%d) = %q, want %q", minutes, got, want)
		}
	}
}

func TestDays(t *testing.T) {
	for n, want := range map[int]string{
		0: "0 дней", 1: "1 день", 3: "3 дня", 5: "5 дней",
		11: "11 дней", 14: "14 дней", 21: "21 день", 111: "111 дней",
	} {
		if got := Days(n); got != want {
			t.Errorf("Days(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{"go": "Go", "математика": "Математика", "": ""} {
		if got := Title(in); got != want {
			t.Errorf("Title(%q) = %q, want %q", in, got, want)
		}
	}
}

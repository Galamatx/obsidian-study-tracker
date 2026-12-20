package format

import "testing"

func TestMinutes(t *testing.T) {
	for minutes, want := range map[int]string{0: "0 мин", 45: "45 мин", 120: "2 ч", 90: "1 ч 30 мин"} {
		if got := Minutes(minutes); got != want {
			t.Errorf("Minutes(%d) = %q, want %q", minutes, got, want)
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

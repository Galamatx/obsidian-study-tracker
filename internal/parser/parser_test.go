package parser

import (
	"maps"
	"slices"
	"testing"
)

func TestParseMinutes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]int
	}{
		{"hours", "Go: 2h", map[string]int{"go": 120}},
		{"minutes", "French: 30m", map[string]int{"french": 30}},
		{"fraction", "Go: 1.5h", map[string]int{"go": 90}},
		{"comma fraction", "Go: 1,5h", map[string]int{"go": 90}},
		{"hours and minutes", "Go: 1h30m", map[string]int{"go": 90}},
		{"space inside duration", "Go: 1h 30m", map[string]int{"go": 90}},
		{"no space after colon", "Go:2h", map[string]int{"go": 120}},
		{"upper case", "GO: 2H", map[string]int{"go": 120}},
		{"list item", "- Go: 2h", map[string]int{"go": 120}},
		{"extra spaces", "   Go  :   2h   ", map[string]int{"go": 120}},
		{"two words", "System Design: 1h", map[string]int{"system design": 60}},
		{"cyrillic", "Математика: 45m", map[string]int{"математика": 45}},
		{"rounding", "Go: 0.33h", map[string]int{"go": 20}},
		{"same subject is summed", "Go: 1h\ngo: 30m", map[string]int{"go": 90}},
		{"several subjects", "Go: 2h\nFrench: 30m", map[string]int{"go": 120, "french": 30}},
		{"windows line endings", "Go: 2h\r\nFrench: 30m\r\n", map[string]int{"go": 120, "french": 30}},
		{"exactly one day", "Go: 24h", map[string]int{"go": 1440}},

		{"empty file", "", nil},
		{"only blank lines", "\n\n  \n", nil},
		{"plain text", "Сегодня учил Go 2h", nil},
		{"no value", "Go:", nil},
		{"no unit", "Go: 2", nil},
		{"unknown unit", "Go: 2d", nil},
		{"text after duration", "Go: 2h было сложно", nil},
		{"no subject", ": 2h", nil},
		{"zero", "Go: 0h", nil},
		{"negative", "Go: -2h", nil},
		{"more than a day", "Go: 25h", nil},
		{"bad line does not break others", "Go: abc\nFrench: 30m", map[string]int{"french": 30}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Parse(tt.input).Minutes
			if !maps.Equal(got, tt.want) {
				t.Errorf("Parse(%q).Minutes = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseTasks(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Task
	}{
		{"open", "- [ ] Написать парсер", []Task{{Text: "Написать парсер"}}},
		{"done", "- [x] Прочитать главу", []Task{{Text: "Прочитать главу", Done: true}}},
		{"done upper case", "- [X] Прочитать главу", []Task{{Text: "Прочитать главу", Done: true}}},
		{"nested", "\t- [ ] Подзадача", []Task{{Text: "Подзадача"}}},
		{"order is kept", "- [ ] a\n- [x] b", []Task{{Text: "a"}, {Text: "b", Done: true}}},

		{"empty task", "- [ ] ", nil},
		{"unknown mark", "- [/] В процессе", nil},
		{"no brackets", "- обычный пункт", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Parse(tt.input).Tasks
			if !slices.Equal(got, tt.want) {
				t.Errorf("Parse(%q).Tasks = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// Время внутри задачи — это план, а не отработанные часы.
func TestParseTaskIsNotStudyTime(t *testing.T) {
	for _, input := range []string{"- [ ] Go: 2h", "- [x] Go: 2h", "- [/] Go: 2h"} {
		if got := Parse(input).Minutes; len(got) != 0 {
			t.Errorf("Parse(%q).Minutes = %v, want empty", input, got)
		}
	}
}

// Package parser разбирает текст daily note: часы по предметам и задачи.
// Про файлы и базу он ничего не знает, поэтому его легко тестировать.
package parser

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"
)

type Task struct {
	Text string
	Done bool
}

// ID — короткий отпечаток текста. Номер строки не подошёл бы: задачу добавили
// выше, номера сдвинулись, и кнопка в старом сообщении отметила бы чужую.
func (t Task) ID() string {
	sum := sha256.Sum256([]byte(t.Text))
	return hex.EncodeToString(sum[:4])
}

type Day struct {
	Minutes map[string]int // предмет в нижнем регистре -> минуты
	Tasks   []Task
}

// Ловим любой чекбокс, даже "- [/]" из плагинов. Иначе "- [/] Go: 2h"
// проскочит дальше и посчитается как часы.
var checkboxRe = regexp.MustCompile(`^- \[(.)\]\s*(.*)$`)

// Parse не возвращает ошибку: в заметке может быть что угодно,
// и непонятная строка — это просто текст, а не повод падать.
func Parse(content string) Day {
	day := Day{Minutes: make(map[string]int)}

	for _, line := range strings.Split(content, "\n") {
		// заодно убирает \r, если файл пришёл с Windows
		line = strings.TrimSpace(line)

		if m := checkboxRe.FindStringSubmatch(line); m != nil {
			if task, ok := parseTask(m[1], m[2]); ok {
				day.Tasks = append(day.Tasks, task)
			}
			continue
		}

		if subject, minutes, ok := parseStudy(line); ok {
			// += потому что за день можно сесть за Go несколько раз
			day.Minutes[subject] += minutes
		}
	}

	return day
}

func parseTask(mark, text string) (Task, bool) {
	if text == "" {
		return Task{}, false
	}
	switch mark {
	case " ":
		return Task{Text: text}, true
	case "x", "X":
		return Task{Text: text, Done: true}, true
	default:
		return Task{}, false
	}
}

func parseStudy(line string) (subject string, minutes int, ok bool) {
	line = strings.TrimPrefix(line, "- ")

	subject, value, found := strings.Cut(line, ":")
	if !found {
		return "", 0, false
	}

	subject = NormalizeSubject(subject)

	// Свойство вида "system_design_hours: 1.5": предмет в имени, часы без единицы.
	if name, ok := strings.CutSuffix(subject, "_hours"); ok {
		subject = strings.ReplaceAll(name, "_", " ")
		value = addHourUnit(value)
	}
	if subject == "" {
		return "", 0, false
	}

	minutes, ok = parseMinutes(value)
	return subject, minutes, ok
}

// ParseEntry понимает короткую запись из чата: "go 1.5h", "go: 2h",
// "system design 1h 30m".
func ParseEntry(text string) (subject string, minutes int, ok bool) {
	text = strings.TrimSpace(text)
	if strings.Contains(text, "\n") {
		return "", 0, false
	}
	if subject, minutes, ok := parseStudy(text); ok {
		return subject, minutes, true
	}

	// Двоеточия нет, поэтому ищем пробел, после которого идёт время.
	for i, r := range text {
		if r != ' ' {
			continue
		}
		if minutes, ok := parseMinutes(text[i:]); ok {
			return NormalizeSubject(text[:i]), minutes, true
		}
	}
	return "", 0, false
}

// NormalizeSubject сводит "go", "Go" и " GO " к одному предмету.
// Запросы пользователя надо прогонять через неё же, иначе "Go" в базе не найдётся.
func NormalizeSubject(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// addHourUnit: "1.5" -> "1.5h". Если единицу всё же написали, не трогаем.
func addHourUnit(value string) string {
	value = strings.TrimSpace(value)
	if value != "" && unicode.IsDigit(rune(value[len(value)-1])) {
		return value + "h"
	}
	return value
}

func parseMinutes(s string) (int, bool) {
	// time.ParseDuration уже умеет 2h, 1.5h и 1h30m, свою регулярку писать незачем.
	// Надо только убрать то, чего он не любит: пробелы, запятые и заглавные буквы.
	s = strings.Join(strings.Fields(s), "")
	s = strings.ReplaceAll(strings.ToLower(s), ",", ".")

	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, false
	}

	// больше суток за раз — точно опечатка, вроде 25h вместо 2.5h
	if d <= 0 || d > 24*time.Hour {
		return 0, false
	}

	minutes := int(math.Round(d.Minutes()))
	return minutes, minutes > 0
}

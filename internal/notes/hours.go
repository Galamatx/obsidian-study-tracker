package notes

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
)

const maxMinutes = 24 * 60

// Имя предмета станет ключом в YAML, поэтому скобки, кавычки и двоеточия
// не пускаем: сломают свойства всей заметки.
var subjectRe = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} _+#&-]{0,39}$`)

// addHours меняет в тексте одну строку, вида "go_hours: 1.5". Если её нет,
// добавляет. Всё остальное возвращает как было.
func addHours(content, subject string, minutes int) (string, error) {
	subject = parser.NormalizeSubject(subject)
	if !subjectRe.MatchString(subject) {
		return "", ErrBadSubject
	}
	key := strings.ReplaceAll(subject, " ", "_") + "_hours"

	lines := strings.Split(content, "\n")
	end := propertiesEnd(lines)
	if end < 0 {
		// свойств в заметке нет, добавляем блок в начало
		line, err := hoursLine(key, minutes)
		if err != nil {
			return "", err
		}
		return "---\n" + line + "\n---\n" + content, nil
	}

	// Заметка могла прийти с Windows, тогда строки кончаются на \r.
	eol := ""
	if strings.HasSuffix(lines[0], "\r") {
		eol = "\r"
	}

	for i := 1; i < end; i++ {
		name, value, found := strings.Cut(lines[i], ":")
		if !found || parser.NormalizeSubject(name) != key {
			continue
		}
		old, err := currentMinutes(lines[i], value)
		if err != nil {
			return "", err
		}
		line, err := hoursLine(strings.TrimSpace(name), old+minutes)
		if err != nil {
			return "", err
		}
		lines[i] = line + eol
		return strings.Join(lines, "\n"), nil
	}

	line, err := hoursLine(key, minutes)
	if err != nil {
		return "", err
	}
	return strings.Join(slices.Insert(lines, end, line+eol), "\n"), nil
}

// propertiesEnd ищет закрывающие "---". Если блока свойств нет, вернёт -1.
func propertiesEnd(lines []string) int {
	if strings.TrimSpace(lines[0]) != "---" {
		return -1
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return i
		}
	}
	return -1
}

func currentMinutes(line, value string) (int, error) {
	// пусто, 0, 0.0, 0h — всё это ноль
	if strings.Trim(value, " \r0.,hm") == "" {
		return 0, nil
	}
	for _, minutes := range parser.Parse(line).Minutes {
		return minutes, nil
	}
	// там что-то своё, затирать не будем
	return 0, fmt.Errorf("unexpected value in %q", strings.TrimSpace(line))
}

func hoursLine(key string, minutes int) (string, error) {
	if minutes > maxMinutes {
		return "", ErrTooMuch
	}
	// Двух знаков хватает: 20 минут — это 0.33, и обратно выходит ровно 20.
	hours := math.Round(float64(minutes)/60*100) / 100
	return key + ": " + strconv.FormatFloat(hours, 'f', -1, 64), nil
}

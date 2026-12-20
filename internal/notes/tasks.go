package notes

import (
	"strings"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
)

// markTask меняет один символ между скобками: "- [ ]" <-> "- [x]".
func markTask(content, taskID string, done bool) (string, error) {
	mark := " "
	if done {
		mark = "x"
	}

	found := false
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		// что считать задачей, решает парсер, второй раз это не описываем
		tasks := parser.Parse(line).Tasks
		if len(tasks) == 0 || tasks[0].ID() != taskID {
			continue
		}
		found = true
		if tasks[0].Done == done {
			continue // уже отмечена, но ниже может быть такая же неотмеченная
		}

		at := strings.Index(line, "[") + 1
		lines[i] = line[:at] + mark + line[at+1:]
		return strings.Join(lines, "\n"), nil
	}

	if !found {
		return "", ErrNoTask
	}
	return content, nil
}

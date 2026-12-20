// Package notes дописывает часы в daily note. Это единственное место,
// где сервис меняет файлы пользователя, поэтому здесь всё с перестраховкой.
package notes

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
)

var (
	ErrNoTask     = errors.New("task not found")
	ErrBadSubject = errors.New("bad subject name")
	ErrTooMuch    = errors.New("more than 24 hours a day")
)

type Writer struct {
	dir string
	mu  sync.Mutex // две записи сразу не должны затереть друг друга
}

func NewWriter(dir string) *Writer {
	return &Writer{dir: dir}
}

// AddTime прибавляет минуты к предмету и возвращает, сколько вышло за день.
// Если заметки ещё нет, создаёт её.
func (w *Writer) AddTime(date, subject string, minutes int) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	path := filepath.Join(w.dir, date+".md")
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return 0, fmt.Errorf("read note: %w", err)
	}

	updated, err := addHours(string(old), subject, minutes)
	if err != nil {
		return 0, err
	}

	// Проверяем себя до записи: наш же парсер должен увидеть ровно то,
	// что мы прибавили. Если нет, лучше не трогать файл вообще.
	subject = parser.NormalizeSubject(subject)
	before := parser.Parse(string(old)).Minutes[subject]
	total := parser.Parse(updated).Minutes[subject]
	if total != before+minutes {
		return 0, fmt.Errorf("check note: got %d minutes, want %d", total, before+minutes)
	}

	if err := replaceFile(path, updated); err != nil {
		return 0, fmt.Errorf("write note: %w", err)
	}
	return total, nil
}

// SetTaskDone ставит или снимает галочку и возвращает, как день выглядит теперь.
// Из базы это брать рано: watcher обновит её только через долю секунды.
func (w *Writer) SetTaskDone(date, taskID string, done bool) (parser.Day, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	path := filepath.Join(w.dir, date+".md")
	old, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return parser.Day{}, ErrNoTask
	}
	if err != nil {
		return parser.Day{}, fmt.Errorf("read note: %w", err)
	}

	updated, err := markTask(string(old), taskID, done)
	if err != nil {
		return parser.Day{}, err
	}
	// кнопку могли нажать дважды, тогда и писать нечего
	if updated != string(old) {
		if err := replaceFile(path, updated); err != nil {
			return parser.Day{}, fmt.Errorf("write note: %w", err)
		}
	}
	return parser.Parse(updated), nil
}

// replaceFile пишет во временный файл рядом и подменяет им старый.
// Если выключат свет посередине, останется целая старая заметка, а не обрывок.
func replaceFile(path, content string) error {
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	// с точки — чтобы Obsidian его не показывал
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tracker-*.tmp")
	if err != nil {
		return err
	}
	// после удачного Rename удалять уже нечего, и это нормально
	defer func() { _ = os.Remove(tmp.Name()) }()

	_, err = tmp.WriteString(content)
	// Join вместо return на каждой строке: файл надо закрыть в любом случае
	err = errors.Join(err, tmp.Chmod(mode), tmp.Sync(), tmp.Close())
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

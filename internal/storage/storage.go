// Package storage хранит разобранные заметки в SQLite.
// База — это по сути кэш: её можно удалить и собрать заново из .md файлов.
package storage

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // регистрирует драйвер "sqlite"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
)

type Storage struct {
	db *sql.DB
}

// Open открывает базу и накатывает миграции.
func Open(ctx context.Context, path string) (*Storage, error) {
	// внешние ключи в SQLite по умолчанию выключены, без них не сработает CASCADE
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// SQLite всё равно пишет по одному. С одним соединением запросы просто
	// встают в очередь, и мы не ловим "database is locked".
	db.SetMaxOpenConns(1)

	if err := migrate(ctx, db); err != nil {
		_ = db.Close() // важнее вернуть ошибку миграции
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Close() error {
	return s.db.Close()
}

// SaveDay целиком заменяет день. Сравнивать старое с новым не пытаемся:
// снести и записать заново проще, и повторный вызов ничего не испортит.
func (s *Storage) SaveDay(ctx context.Context, date string, day parser.Day) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	// после удачного Commit этот Rollback уже ничего не делает
	defer func() { _ = tx.Rollback() }()

	// часы и задачи удалятся сами, по CASCADE
	if _, err := tx.ExecContext(ctx, `DELETE FROM days WHERE date = ?`, date); err != nil {
		return fmt.Errorf("delete old day: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO days (date) VALUES (?)`, date); err != nil {
		return fmt.Errorf("insert day: %w", err)
	}

	for subject, minutes := range day.Minutes {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO study (date, subject, minutes) VALUES (?, ?, ?)`,
			date, subject, minutes)
		if err != nil {
			return fmt.Errorf("insert subject %q: %w", subject, err)
		}
	}

	for i, task := range day.Tasks {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO tasks (date, position, text, done) VALUES (?, ?, ?, ?)`,
			date, i, task.Text, task.Done)
		if err != nil {
			return fmt.Errorf("insert task %d: %w", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// DeleteDay нужен на случай, когда заметку удалили.
func (s *Storage) DeleteDay(ctx context.Context, date string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM days WHERE date = ?`, date); err != nil {
		return fmt.Errorf("delete day: %w", err)
	}
	return nil
}

// Dates возвращает все даты, которые сейчас есть в базе.
func (s *Storage) Dates(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT date FROM days ORDER BY date`)
	if err != nil {
		return nil, fmt.Errorf("get dates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var dates []string
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return nil, fmt.Errorf("scan date: %w", err)
		}
		dates = append(dates, date)
	}
	return dates, rows.Err()
}

// Day возвращает день из базы. Если заметки не было, вернёт пустой день:
// «ничего не записал» — обычная ситуация, а не ошибка.
func (s *Storage) Day(ctx context.Context, date string) (parser.Day, error) {
	minutes, err := s.minutes(ctx, date)
	if err != nil {
		return parser.Day{}, fmt.Errorf("get minutes: %w", err)
	}
	tasks, err := s.tasks(ctx, date)
	if err != nil {
		return parser.Day{}, fmt.Errorf("get tasks: %w", err)
	}
	return parser.Day{Minutes: minutes, Tasks: tasks}, nil
}

// Study — сколько минут ушло на предмет в конкретный день.
type Study struct {
	Date    string
	Subject string
	Minutes int
}

// StudyBetween возвращает записи за период, обе границы включены.
func (s *Storage) StudyBetween(ctx context.Context, from, to string) ([]Study, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT date, subject, minutes FROM study WHERE date BETWEEN ? AND ?`, from, to)
	if err != nil {
		return nil, fmt.Errorf("get study: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var result []Study
	for rows.Next() {
		var st Study
		if err := rows.Scan(&st.Date, &st.Subject, &st.Minutes); err != nil {
			return nil, fmt.Errorf("scan study: %w", err)
		}
		result = append(result, st)
	}
	return result, rows.Err()
}

// SubjectDates возвращает дни, когда предметом занимались хотя бы минуту.
func (s *Storage) SubjectDates(ctx context.Context, subject string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT date FROM study WHERE subject = ?`, subject)
	if err != nil {
		return nil, fmt.Errorf("get subject dates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var dates []string
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return nil, fmt.Errorf("scan date: %w", err)
		}
		dates = append(dates, date)
	}
	return dates, rows.Err()
}

func (s *Storage) minutes(ctx context.Context, date string) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT subject, minutes FROM study WHERE date = ?`, date)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	result := make(map[string]int)
	for rows.Next() {
		var subject string
		var minutes int
		if err := rows.Scan(&subject, &minutes); err != nil {
			return nil, err
		}
		result[subject] = minutes
	}
	// цикл мог закончиться и из-за ошибки, а не потому что строки кончились
	return result, rows.Err()
}

func (s *Storage) tasks(ctx context.Context, date string) ([]parser.Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT text, done FROM tasks WHERE date = ? ORDER BY position`, date)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var result []parser.Task
	for rows.Next() {
		var task parser.Task
		if err := rows.Scan(&task.Text, &task.Done); err != nil {
			return nil, err
		}
		result = append(result, task)
	}
	return result, rows.Err()
}

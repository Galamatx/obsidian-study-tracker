package bot

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/notes"
	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/stats"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

const owner = 42

// «Сегодня» здесь всегда четверг, 15 января 2026. Токен выдуманный:
// до Telegram эти тесты не доходят.
func newTest(t *testing.T, chatID int64, texts map[string]string) (*Bot, *storage.Storage) {
	t.Helper()
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	for date, text := range texts {
		if err := store.SaveDay(t.Context(), date, parser.Parse(text)); err != nil {
			t.Fatalf("save %s: %v", date, err)
		}
	}

	now := func() time.Time { return time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC) }
	cfg := Config{Token: "test-token", ChatID: chatID, StreakSubject: "go"}
	b, err := New(cfg, stats.New(store), store, notes.NewWriter(t.TempDir()), now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return b, store
}

func TestAnswer(t *testing.T) {
	b, _ := newTest(t, owner, map[string]string{
		"2026-01-14": "Go: 1h\nFrench: 1h",
		"2026-01-15": "Go: 1.5h\nFrench: 30m\n- [x] Прочитать главу\n- [ ] Написать тесты",
	})

	today := "Сегодня: 2 ч\n• Go — 1 ч 30 мин\n• French — 30 мин\n\nЗадачи:\n✅ Прочитать главу\n⬜️ Написать тесты\n"

	tests := []struct {
		name string
		text string
		want string
	}{
		{"today", "/today", today},
		{"upper case", "/TODAY", today},
		{"command from group", "/today@study_bot", today},
		{"week", "/week", "Эта неделя: 4 ч\n• Go — 2 ч 30 мин\n• French — 1 ч 30 мин\n"},
		{"streak", "/streak", "🔥 Go: 2 дня подряд"},
		{"streak for any subject", "/streak French", "🔥 French: 2 дня подряд"},
		{"no streak", "/streak piano", "Piano: серии пока нет. Начни сегодня!"},
		{"start", "/start", help},
		{"just text", "привет", help},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := b.answer(t.Context(), owner, tt.text); got != tt.want {
				t.Errorf("answer(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestAddTime(t *testing.T) {
	b, _ := newTest(t, owner, nil)

	// порядок важен: каждое сообщение прибавляет к предыдущим
	for _, step := range []struct{ text, want string }{
		{"go 1.5h", "Записал: Go +1 ч 30 мин\nСегодня всего: 1 ч 30 мин"},
		{"Go: 30m", "Записал: Go +30 мин\nСегодня всего: 2 ч"},
		{"go 23h", "Получается больше 24 часов за день. Ничего не записал."},
		{"[x] 1h", "Не понял название предмета. Пиши просто: go 1.5h"},
		{"go 5m", "Записал: Go +5 мин\nСегодня всего: 2 ч 5 мин"},
	} {
		if got := b.answer(t.Context(), owner, step.text); got != step.want {
			t.Errorf("answer(%q) = %q, want %q", step.text, got, step.want)
		}
	}
}

func TestStrangerGetsNothing(t *testing.T) {
	b, _ := newTest(t, owner, nil)
	if got := b.answer(t.Context(), 666, "/today"); got != "" {
		t.Errorf("answer to stranger = %q, want silence", got)
	}
}

func TestWithoutChatIDOnlyShowsIt(t *testing.T) {
	b, _ := newTest(t, 0, map[string]string{"2026-01-15": "Go: 1h"})
	got := b.answer(t.Context(), 777, "/today")
	if !strings.Contains(got, "TELEGRAM_CHAT_ID=777") || strings.Contains(got, "Go") {
		t.Errorf("answer = %q, want only chat id hint", got)
	}
}

func TestDatabaseErrorIsHidden(t *testing.T) {
	b, store := newTest(t, owner, nil)
	_ = store.Close()
	for _, text := range []string{"/today", "/week", "/streak"} {
		if got := b.answer(t.Context(), owner, text); !strings.HasPrefix(got, "Что-то сломалось") {
			t.Errorf("answer(%q) = %q, want generic error", text, got)
		}
	}
}

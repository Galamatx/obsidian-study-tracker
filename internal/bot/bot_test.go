package bot

import (
	"os"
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

func (b *Bot) ask(t *testing.T, text string) reply {
	t.Helper()
	return b.answer(t.Context(), owner, text, b.now())
}

func TestAnswer(t *testing.T) {
	b, _ := newTest(t, owner, map[string]string{
		"2026-01-14": "Go: 1h\nFrench: 1h",
		"2026-01-15": "Go: 1.5h\nFrench: 30m\n- [x] Прочитать главу\n- [ ] #build Написать тесты",
	})

	today := "<b>Today · 2h</b>\n" +
		"Go 1h 30m · French 30m\n" +
		"Go streak: 2 days\n\n" +
		"<b>Tasks</b>  ▰▰▰▰▰▱▱▱▱▱  1 of 2\n\n" +
		"1. Написать тесты  #build\n\n" +
		"<blockquote expandable>Done:\n✓ Прочитать главу</blockquote>\n"

	week := "<b>Week · 4h</b>\n\n<pre>" +
		"Mon  –\nTue  –\n" +
		"Wed  2h       ▇▇▇▇▇▇▇▇\n" +
		"Thu  2h       ▇▇▇▇▇▇▇▇\n" +
		"Fri  –\nSat  –\nSun  –\n" +
		"</pre>\nGo 2h 30m · French 1h 30m\n"

	tests := []struct {
		name string
		text string
		want string
	}{
		{"today", "/today", today},
		{"upper case", "/TODAY", today},
		{"command from group", "/today@study_bot", today},
		{"week", "/week", week},
		{"streak", "/streak", "🔥 <b>Go: 2 days in a row</b>"},
		{"streak for any subject", "/streak French", "🔥 <b>French: 2 days in a row</b>"},
		{"no streak", "/streak piano", "Piano: no streak yet. Start today!"},
		{"html in subject", "/streak <b>", "&lt;b&gt;: no streak yet. Start today!"},
		{"start", "/start", help},
		{"just text", "hello", help},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := b.ask(t, tt.text).text; got != tt.want {
				t.Errorf("answer(%q) = %q\nwant %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestAddTime(t *testing.T) {
	b, _ := newTest(t, owner, nil)

	// порядок важен: каждое сообщение прибавляет к предыдущим
	for _, step := range []struct{ text, want string }{
		{"go 1.5h", "Logged: <b>Go +1h 30m</b>\nTotal for today: 1h 30m"},
		{"Go: 30m", "Logged: <b>Go +30m</b>\nTotal for today: 2h"},
		{"go 23h", "That's over 24 hours in one day. Nothing logged."},
		{"[x] 1h", "Didn't get the subject. Just write: <code>go 1.5h</code>"},
		{"go 5m", "Logged: <b>Go +5m</b>\nTotal for today: 2h 5m"},
	} {
		if got := b.ask(t, step.text).text; got != step.want {
			t.Errorf("answer(%q) = %q, want %q", step.text, got, step.want)
		}
	}
}

// Написал вечером, а Mac проснулся только утром.
func TestLateMessageGoesToItsOwnDay(t *testing.T) {
	b, _ := newTest(t, owner, nil)
	got := b.answer(t.Context(), owner, "go 1h", b.now().AddDate(0, 0, -1)).text
	if want := "Logged: <b>Go +1h</b>\nTotal for Jan 14: 1h"; got != want {
		t.Errorf("answer = %q, want %q", got, want)
	}
}

func TestDoneAndUndoButtons(t *testing.T) {
	b, _ := newTest(t, owner, nil)
	dir := t.TempDir()
	b.notes = notes.NewWriter(dir)
	if err := os.WriteFile(filepath.Join(dir, "2026-01-15.md"), []byte("- [ ] a\n- [ ] b\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	data := taskData("done", "2026-01-15", parser.Task{Text: "a"}.ID())
	r, notice := b.press(t.Context(), data)
	if notice != "Done ✓" || !strings.Contains(r.text, "1 of 2") || !strings.Contains(r.text, "\n1. b") {
		t.Fatalf("after done: %q, %q", notice, r.text)
	}

	undo := r.buttons[len(r.buttons)-1][0]
	r, _ = b.press(t.Context(), undo.data)
	if !strings.Contains(r.text, "0 of 2") {
		t.Errorf("after undo: %q", r.text)
	}
}

func TestBadButtons(t *testing.T) {
	b, _ := newTest(t, owner, nil)
	for _, data := range []string{"", "nope", "done", "done:../../secret:abc", "done:2026-01-15:abc"} {
		if r, notice := b.press(t.Context(), data); r.text != "" || notice == "" {
			t.Errorf("press(%q) = %q, %q, want only notice", data, r.text, notice)
		}
	}
}

// Длиннее 64 байт Telegram не примет, и сообщение не отправится вообще.
func TestButtonDataFitsLimit(t *testing.T) {
	data := taskData("done", "2026-01-15", parser.Task{Text: strings.Repeat("длинно ", 50)}.ID())
	if len(data) > 64 {
		t.Errorf("button data is %d bytes, limit 64", len(data))
	}
}

func TestStrangerGetsNothing(t *testing.T) {
	b, _ := newTest(t, owner, nil)
	if got := b.answer(t.Context(), 666, "/today", b.now()); got.text != "" {
		t.Errorf("answer to stranger = %q, want silence", got.text)
	}
}

func TestWithoutChatIDOnlyShowsIt(t *testing.T) {
	b, _ := newTest(t, 0, map[string]string{"2026-01-15": "Go: 1h"})
	got := b.answer(t.Context(), 777, "/today", b.now()).text
	if !strings.Contains(got, "TELEGRAM_CHAT_ID=777") || strings.Contains(got, "Go") {
		t.Errorf("answer = %q, want only chat id hint", got)
	}
}

func TestDatabaseErrorIsHidden(t *testing.T) {
	b, store := newTest(t, owner, nil)
	_ = store.Close()
	for _, text := range []string{"/today", "/week", "/streak", "/remind"} {
		if got := b.ask(t, text).text; got != errorText {
			t.Errorf("answer(%q) = %q, want generic error", text, got)
		}
	}
	if r, notice := b.press(t.Context(), "today"); r.text != "" || notice != errorText {
		t.Errorf("press = %q, %q, want generic error", r.text, notice)
	}
}

func TestTaskHTML(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain", "Учить Go", "Учить Go"},
		{"tag goes last", "#nc NeetCode: 3 problems", "NeetCode: 3 problems  #nc"},
		{"link", "#build [Tracker](https://a.b/c#d): parse `add`", `<a href="https://a.b/c#d">Tracker</a>: parse <code>add</code>  #build`},
		{"bold and wiki links", "**Важно**: [[Go]], [[notes/sql|SQL]]", "<b>Важно</b>: Go, SQL"},
		{"html is escaped", "a < b && <script>", "a &lt; b &amp;&amp; &lt;script&gt;"},
		{"html inside code", "`<b>`", "<code>&lt;b&gt;</code>"},
		{"quote in link", `[x](https://a.b/"onclick)`, `<a href="https://a.b/&#34;onclick">x</a>`},
		{"not a web link", "[x](javascript:alert)", "[x](javascript:alert)"},
		{"issue number is not a tag", "fix #12", "fix #12"},
		{"only tag", "#review", "#review"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := taskHTML(tt.in); got != tt.want {
				t.Errorf("taskHTML(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

package config

import (
	"log/slog"
	"path/filepath"
	"testing"
)

// setEnv задаёт все переменные, чтобы тест не зависел от окружения машины.
func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range []string{"NOTES_DIR", "DB_PATH", "HTTP_ADDR", "TIMEZONE", "LOG_LEVEL", "STREAK_SUBJECT",
		"TELEGRAM_TOKEN", "TELEGRAM_CHAT_ID", "REMINDERS"} {
		t.Setenv(key, env[key])
	}
}

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	setEnv(t, map[string]string{"NOTES_DIR": dir})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.NotesDir != dir {
		t.Errorf("NotesDir = %q, want %q", cfg.NotesDir, dir)
	}
	if cfg.DBPath != "tracker.db" {
		t.Errorf("DBPath = %q, want tracker.db", cfg.DBPath)
	}
	if cfg.HTTPAddr != "localhost:8080" {
		t.Errorf("HTTPAddr = %q, want localhost:8080", cfg.HTTPAddr)
	}
	if cfg.StreakSubject != "go" {
		t.Errorf("StreakSubject = %q, want go", cfg.StreakSubject)
	}
	if cfg.Location.String() != "Local" {
		t.Errorf("Location = %v, want Local", cfg.Location)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want INFO", cfg.LogLevel)
	}
}

func TestLoadErrors(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name string
		env  map[string]string
	}{
		{"no notes dir", map[string]string{}},
		{"notes dir does not exist", map[string]string{"NOTES_DIR": filepath.Join(dir, "missing")}},
		{"bad timezone", map[string]string{"NOTES_DIR": dir, "TIMEZONE": "Mars/Base"}},
		{"bad chat id", map[string]string{"NOTES_DIR": dir, "TELEGRAM_CHAT_ID": "@me"}},
		{"bad log level", map[string]string{"NOTES_DIR": dir, "LOG_LEVEL": "loud"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)
			if _, err := Load(); err == nil {
				t.Fatal("Load() error = nil, want error")
			}
		})
	}
}

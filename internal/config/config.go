// Package config читает настройки сервиса из переменных окружения.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

// Config — все настройки сервиса. Собирается один раз при старте.
type Config struct {
	NotesDir string         // папка с daily notes
	DBPath   string         // файл SQLite
	HTTPAddr string         // адрес HTTP-сервера, например "localhost:8080"; "off" — без страницы и API
	Location *time.Location // часовой пояс, по которому определяется «сегодня»
	LogLevel slog.Level

	TelegramToken  string // пустой — бот выключен
	TelegramChatID int64  // кому бот отвечает, 0 — ещё не настроен

	Reminders string // расписание в формате cron, "off" — не напоминать

	StreakSubject string // по какому предмету считаем серию, если не попросили другой
}

// Load читает переменные окружения и проверяет их.
func Load() (Config, error) {
	cfg := Config{
		NotesDir: os.Getenv("NOTES_DIR"),
		DBPath:   getEnv("DB_PATH", "tracker.db"),
		HTTPAddr: getEnv("HTTP_ADDR", "localhost:8080"),

		TelegramToken: os.Getenv("TELEGRAM_TOKEN"),
		Reminders:     getEnv("REMINDERS", "0 7-21/2 * * *"),
		StreakSubject: getEnv("STREAK_SUBJECT", "go"),
	}

	if cfg.NotesDir == "" {
		return Config{}, errors.New("NOTES_DIR is required")
	}
	info, err := os.Stat(cfg.NotesDir)
	if err != nil {
		return Config{}, fmt.Errorf("check NOTES_DIR: %w", err)
	}
	if !info.IsDir() {
		return Config{}, fmt.Errorf("NOTES_DIR %q is not a directory", cfg.NotesDir)
	}

	cfg.Location, err = time.LoadLocation(getEnv("TIMEZONE", "Local"))
	if err != nil {
		return Config{}, fmt.Errorf("parse TIMEZONE: %w", err)
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(getEnv("LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("parse LOG_LEVEL: %w", err)
	}

	if value := os.Getenv("TELEGRAM_CHAT_ID"); value != "" {
		cfg.TelegramChatID, err = strconv.ParseInt(value, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("parse TELEGRAM_CHAT_ID: %w", err)
		}
	}

	return cfg, nil
}

// getEnv возвращает значение переменной или fallback, если она пустая.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

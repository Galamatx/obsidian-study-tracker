package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// Отдельные типы для ответа, чтобы правка парсера случайно не поменяла API.
type taskResponse struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type tasksResponse struct {
	Date  string         `json:"date"`
	Tasks []taskResponse `json:"tasks"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (s *Server) handleDay(w http.ResponseWriter, r *http.Request) {
	date, ok := s.dateParam(w, r)
	if !ok {
		return
	}
	day, err := s.stats.Day(r.Context(), date)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, day)
}

func (s *Server) handleWeek(w http.ResponseWriter, r *http.Request) {
	date, ok := s.dateParam(w, r)
	if !ok {
		return
	}
	week, err := s.stats.Week(r.Context(), date)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, week)
}

func (s *Server) handleStreak(w http.ResponseWriter, r *http.Request) {
	subject := r.URL.Query().Get("subject")
	if subject == "" {
		subject = s.streakSubject
	}
	streak, err := s.stats.Streak(r.Context(), subject, s.now())
	if err != nil {
		writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, streak)
}

func (s *Server) handleTasksToday(w http.ResponseWriter, r *http.Request) {
	date := s.now().Format(time.DateOnly)
	day, err := s.store.Day(r.Context(), date)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	// make, а не var: nil-срез превратился бы в null, а клиенту удобнее []
	tasks := make([]taskResponse, 0, len(day.Tasks))
	for _, task := range day.Tasks {
		tasks = append(tasks, taskResponse{Text: task.Text, Done: task.Done})
	}
	writeJSON(w, http.StatusOK, tasksResponse{Date: date, Tasks: tasks})
}

// dateParam читает ?date=2026-01-15, без параметра берёт сегодня.
// Если дата кривая, сам отвечает 400 и возвращает false.
func (s *Server) dateParam(w http.ResponseWriter, r *http.Request) (time.Time, bool) {
	value := r.URL.Query().Get("date")
	if value == "" {
		return s.now(), true
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "date must look like 2026-01-15"})
		return time.Time{}, false
	}
	return date, true
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		// статус уже ушёл, остаётся только записать в лог
		slog.Warn("write response", "error", err)
	}
}

// Подробности пишем себе в лог, а наружу внутренности базы не показываем.
func writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "path", r.URL.Path, "error", err)
	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
}

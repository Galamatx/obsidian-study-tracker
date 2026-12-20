// Package stats считает итоги за день и неделю и серию дней.
// API, бот и веб-страница берут цифры отсюда, чтобы у всех они совпадали.
package stats

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"time"

	"github.com/Galamatx/obsidian-study-tracker/internal/parser"
	"github.com/Galamatx/obsidian-study-tracker/internal/storage"
)

type Day struct {
	Date     string         `json:"date"`
	Total    int            `json:"total_minutes"`
	Subjects map[string]int `json:"subjects"` // предмет -> минуты
}

type Week struct {
	From     string         `json:"from"`
	To       string         `json:"to"`
	Total    int            `json:"total_minutes"`
	Subjects map[string]int `json:"subjects"`
	Days     []Day          `json:"days"` // всегда семь, с понедельника, пустые тоже
}

type Streak struct {
	Subject string `json:"subject"`
	Days    int    `json:"days"`
}

// Service сам не спрашивает, который час: «сегодня» ему передают.
// Поэтому в тестах можно подставить любую дату.
type Service struct {
	store *storage.Storage
}

func New(store *storage.Storage) *Service {
	return &Service{store: store}
}

func (s *Service) Day(ctx context.Context, date time.Time) (Day, error) {
	days, err := s.days(ctx, calendarDay(date), 1)
	if err != nil {
		return Day{}, err
	}
	return days[0], nil
}

// Week считает неделю с понедельника по воскресенье, в которую попадает date.
func (s *Service) Week(ctx context.Context, date time.Time) (Week, error) {
	days, err := s.days(ctx, monday(calendarDay(date)), 7)
	if err != nil {
		return Week{}, err
	}

	week := Week{
		From:     days[0].Date,
		To:       days[6].Date,
		Subjects: make(map[string]int),
		Days:     days,
	}
	for _, day := range days {
		week.Total += day.Total
		for subject, minutes := range day.Subjects {
			week.Subjects[subject] += minutes
		}
	}
	return week, nil
}

// Streak считает, сколько дней подряд занимались предметом.
func (s *Service) Streak(ctx context.Context, subject string, today time.Time) (Streak, error) {
	subject = parser.NormalizeSubject(subject)

	dates, err := s.store.SubjectDates(ctx, subject)
	if err != nil {
		return Streak{}, err
	}
	studied := make(map[string]bool, len(dates))
	for _, date := range dates {
		studied[date] = true
	}

	day := calendarDay(today)
	// Сегодня ещё не занимался — серия не сгорела, день-то не кончился.
	if !studied[format(day)] {
		day = day.AddDate(0, 0, -1)
	}

	streak := Streak{Subject: subject}
	for studied[format(day)] {
		streak.Days++
		day = day.AddDate(0, 0, -1)
	}
	return streak, nil
}

// TopSubjects сортирует предметы: где больше минут, тот и первый.
// Порядок в map случайный, без сортировки список каждый раз бы перемешивался.
func TopSubjects(subjects map[string]int) []string {
	return slices.SortedFunc(maps.Keys(subjects), func(a, b string) int {
		return cmp.Or(
			cmp.Compare(subjects[b], subjects[a]),
			cmp.Compare(a, b), // поровну — по алфавиту
		)
	})
}

// days собирает count дней подряд. Дни без записей остаются с нулём,
// чтобы на графике не было дырок.
func (s *Service) days(ctx context.Context, from time.Time, count int) ([]Day, error) {
	days := make([]Day, count)
	index := make(map[string]int, count) // дата -> место в days
	for i := range days {
		date := format(from.AddDate(0, 0, i))
		days[i] = Day{Date: date, Subjects: make(map[string]int)}
		index[date] = i
	}

	// один запрос на весь период, а не по запросу на каждый день
	study, err := s.store.StudyBetween(ctx, days[0].Date, days[count-1].Date)
	if err != nil {
		return nil, err
	}
	for _, st := range study {
		day := &days[index[st.Date]]
		day.Subjects[st.Subject] = st.Minutes
		day.Total += st.Minutes
	}
	return days, nil
}

// calendarDay оставляет от времени только дату. Дальше считаем в UTC:
// там нет перевода часов, и «плюс день» всегда ровно следующий день.
func calendarDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func monday(day time.Time) time.Time {
	// В Go неделя начинается с воскресенья (0). Сдвигаем: пн = 0, вс = 6.
	offset := (int(day.Weekday()) + 6) % 7
	return day.AddDate(0, 0, -offset)
}

func format(day time.Time) string {
	return day.Format(time.DateOnly)
}

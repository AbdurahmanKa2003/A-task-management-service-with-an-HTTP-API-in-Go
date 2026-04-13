package task

import (
	"errors"
	"time"
)

// RecurrenceType определяет тип повторяемости задачи.
type RecurrenceType string

const (
	RecurrenceDaily    RecurrenceType = "daily"
	RecurrenceMonthly  RecurrenceType = "monthly"
	RecurrenceSpecific RecurrenceType = "specific"
	RecurrenceEvenOdd  RecurrenceType = "even_odd"
)

func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecific, RecurrenceEvenOdd:
		return true
	default:
		return false
	}
}

// EvenOddType задаёт чётные или нечётные дни месяца.
type EvenOddType string

const (
	EvenDays EvenOddType = "even"
	OddDays  EvenOddType = "odd"
)

func (e EvenOddType) Valid() bool {
	return e == EvenDays || e == OddDays
}

// RecurrenceSettings описывает расписание автоматического создания задач.
// Привязывается к задаче-шаблону (Task.IsTemplate = true).
type RecurrenceSettings struct {
	ID     int64
	TaskID int64

	Type RecurrenceType

	// Daily: задача создаётся каждые IntervalDays дней.
	IntervalDays *int

	// Monthly: задача создаётся в MonthDay-й день каждого месяца (1–30).
	MonthDay *int

	// Specific: задача создаётся только на перечисленные даты.
	SpecificDates []time.Time

	// EvenOdd: задача создаётся в чётные или нечётные числа месяца.
	EvenOdd *EvenOddType

	// StartsAt — дата начала действия расписания (включительно).
	// Nil означает "начиная с сегодня".
	StartsAt *time.Time

	// EndsAt — дата окончания (включительно). Nil = бессрочно.
	EndsAt *time.Time

	// LastScheduledAt — дата, на которую планировщик последний раз генерировал задачи.
	LastScheduledAt *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Validate проверяет корректность настроек с учётом выбранного типа.
func (r *RecurrenceSettings) Validate() error {
	if !r.Type.Valid() {
		return errors.New("invalid recurrence type")
	}

	switch r.Type {
	case RecurrenceDaily:
		if r.IntervalDays == nil || *r.IntervalDays < 1 {
			return errors.New("interval_days must be >= 1 for daily recurrence")
		}

	case RecurrenceMonthly:
		if r.MonthDay == nil || *r.MonthDay < 1 || *r.MonthDay > 30 {
			return errors.New("month_day must be between 1 and 30 for monthly recurrence")
		}

	case RecurrenceSpecific:
		if len(r.SpecificDates) == 0 {
			return errors.New("specific_dates must not be empty for specific recurrence")
		}

	case RecurrenceEvenOdd:
		if r.EvenOdd == nil || !r.EvenOdd.Valid() {
			return errors.New("even_odd must be 'even' or 'odd' for even_odd recurrence")
		}
	}

	if r.StartsAt != nil && r.EndsAt != nil && r.EndsAt.Before(*r.StartsAt) {
		return errors.New("ends_at must not be before starts_at")
	}

	return nil
}

// ShouldRunOn возвращает true, если по данному расписанию нужно
// создать задачу на указанную дату.
func (r *RecurrenceSettings) ShouldRunOn(date time.Time) bool {
	date = truncateToDay(date)

	if r.StartsAt != nil && date.Before(truncateToDay(*r.StartsAt)) {
		return false
	}
	if r.EndsAt != nil && date.After(truncateToDay(*r.EndsAt)) {
		return false
	}

	switch r.Type {
	case RecurrenceDaily:
		if r.IntervalDays == nil {
			return false
		}
		start := r.StartsAt
		if start == nil {
			t := r.CreatedAt
			start = &t
		}
		startDay := truncateToDay(*start)
		diff := int(date.Sub(startDay).Hours() / 24)
		return diff >= 0 && diff%*r.IntervalDays == 0

	case RecurrenceMonthly:
		if r.MonthDay == nil {
			return false
		}
		return date.Day() == *r.MonthDay

	case RecurrenceSpecific:
		for _, d := range r.SpecificDates {
			if truncateToDay(d).Equal(date) {
				return true
			}
		}
		return false

	case RecurrenceEvenOdd:
		if r.EvenOdd == nil {
			return false
		}
		day := date.Day()
		if *r.EvenOdd == EvenDays {
			return day%2 == 0
		}
		return day%2 != 0
	}

	return false
}

func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

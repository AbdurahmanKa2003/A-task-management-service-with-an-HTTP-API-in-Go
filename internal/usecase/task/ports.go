package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)

	// Recurrence
	CreateRecurrence(ctx context.Context, r *taskdomain.RecurrenceSettings) (*taskdomain.RecurrenceSettings, error)
	GetRecurrenceByTaskID(ctx context.Context, taskID int64) (*taskdomain.RecurrenceSettings, error)
	UpdateRecurrence(ctx context.Context, r *taskdomain.RecurrenceSettings) (*taskdomain.RecurrenceSettings, error)
	DeleteRecurrence(ctx context.Context, taskID int64) error
	// ListActiveRecurrences возвращает все расписания, которые нужно обработать на дату date.
	ListActiveRecurrences(ctx context.Context, date time.Time) ([]taskdomain.RecurrenceSettings, error)
	// UpdateLastScheduledAt обновляет дату последней генерации задачи.
	UpdateLastScheduledAt(ctx context.Context, recurrenceID int64, date time.Time) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

// RecurrenceInput содержит настройки периодичности при создании/обновлении задачи.
type RecurrenceInput struct {
	Type          taskdomain.RecurrenceType
	IntervalDays  *int
	MonthDay      *int
	SpecificDates []time.Time
	EvenOdd       *taskdomain.EvenOddType
	StartsAt      *time.Time
	EndsAt        *time.Time
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	ScheduledAt *time.Time
	Recurrence  *RecurrenceInput
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	ScheduledAt *time.Time
	Recurrence  *RecurrenceInput
}

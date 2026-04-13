package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

// ─── Request DTOs ────────────────────────────────────────────────────────────

type recurrenceInputDTO struct {
	Type          taskdomain.RecurrenceType  `json:"type"`
	IntervalDays  *int                       `json:"interval_days,omitempty"`
	MonthDay      *int                       `json:"month_day,omitempty"`
	SpecificDates []string                   `json:"specific_dates,omitempty"` // "YYYY-MM-DD"
	EvenOdd       *taskdomain.EvenOddType    `json:"even_odd,omitempty"`
	StartsAt      *string                    `json:"starts_at,omitempty"` // "YYYY-MM-DD"
	EndsAt        *string                    `json:"ends_at,omitempty"`   // "YYYY-MM-DD"
}

type taskMutationDTO struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Status      taskdomain.Status   `json:"status"`
	ScheduledAt *time.Time          `json:"scheduled_at,omitempty"`
	Recurrence  *recurrenceInputDTO `json:"recurrence,omitempty"`
}

// toUsecaseRecurrence конвертирует DTO в usecase-модель.
// Возвращает ошибку при невалидном формате дат.
func (d *recurrenceInputDTO) toUsecaseRecurrence() (*taskusecase.RecurrenceInput, error) {
	if d == nil {
		return nil, nil
	}

	input := &taskusecase.RecurrenceInput{
		Type:         d.Type,
		IntervalDays: d.IntervalDays,
		MonthDay:     d.MonthDay,
		EvenOdd:      d.EvenOdd,
	}

	for _, s := range d.SpecificDates {
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			return nil, err
		}
		input.SpecificDates = append(input.SpecificDates, t)
	}

	if d.StartsAt != nil {
		t, err := time.Parse("2006-01-02", *d.StartsAt)
		if err != nil {
			return nil, err
		}
		input.StartsAt = &t
	}

	if d.EndsAt != nil {
		t, err := time.Parse("2006-01-02", *d.EndsAt)
		if err != nil {
			return nil, err
		}
		input.EndsAt = &t
	}

	return input, nil
}

// ─── Response DTOs ───────────────────────────────────────────────────────────

type recurrenceDTO struct {
	ID            int64                     `json:"id"`
	Type          taskdomain.RecurrenceType `json:"type"`
	IntervalDays  *int                      `json:"interval_days,omitempty"`
	MonthDay      *int                      `json:"month_day,omitempty"`
	SpecificDates []string                  `json:"specific_dates,omitempty"`
	EvenOdd       *taskdomain.EvenOddType   `json:"even_odd,omitempty"`
	StartsAt      *string                   `json:"starts_at,omitempty"`
	EndsAt        *string                   `json:"ends_at,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt *time.Time        `json:"scheduled_at,omitempty"`
	IsTemplate  bool              `json:"is_template"`
	TemplateID  *int64            `json:"template_id,omitempty"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	dto := taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		ScheduledAt: task.ScheduledAt,
		IsTemplate:  task.IsTemplate,
		TemplateID:  task.TemplateID,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	if task.Recurrence != nil {
		rec := task.Recurrence
		rdto := &recurrenceDTO{
			ID:           rec.ID,
			Type:         rec.Type,
			IntervalDays: rec.IntervalDays,
			MonthDay:     rec.MonthDay,
			EvenOdd:      rec.EvenOdd,
		}
		for _, d := range rec.SpecificDates {
			rdto.SpecificDates = append(rdto.SpecificDates, d.Format("2006-01-02"))
		}
		if rec.StartsAt != nil {
			s := rec.StartsAt.Format("2006-01-02")
			rdto.StartsAt = &s
		}
		if rec.EndsAt != nil {
			s := rec.EndsAt.Format("2006-01-02")
			rdto.EndsAt = &s
		}
		dto.Recurrence = rdto
	}

	return dto
}

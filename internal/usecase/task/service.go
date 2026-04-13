package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledAt: normalized.ScheduledAt,
		IsTemplate:  normalized.Recurrence != nil,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	if normalized.Recurrence != nil {
		rec := buildRecurrenceSettings(created.ID, normalized.Recurrence, now)
		savedRec, err := s.repo.CreateRecurrence(ctx, rec)
		if err != nil {
			// Удаляем только что созданную задачу, чтобы не оставлять
			// шаблон без настроек периодичности.
			_ = s.repo.Delete(ctx, created.ID)
			return nil, fmt.Errorf("create recurrence: %w", err)
		}
		created.Recurrence = savedRec
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if task.IsTemplate {
		rec, err := s.repo.GetRecurrenceByTaskID(ctx, id)
		if err == nil {
			task.Recurrence = rec
		}
	}

	return task, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledAt: normalized.ScheduledAt,
		IsTemplate:  normalized.Recurrence != nil,
		UpdatedAt:   now,
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	// Обновляем или создаём настройки периодичности.
	if normalized.Recurrence != nil {
		existing, getErr := s.repo.GetRecurrenceByTaskID(ctx, id)
		if getErr != nil {
			// Расписания ещё нет — создаём.
			rec := buildRecurrenceSettings(id, normalized.Recurrence, now)
			savedRec, createErr := s.repo.CreateRecurrence(ctx, rec)
			if createErr != nil {
				return nil, fmt.Errorf("create recurrence: %w", createErr)
			}
			updated.Recurrence = savedRec
		} else {
			// Расписание есть — обновляем.
			existing.Type = normalized.Recurrence.Type
			existing.IntervalDays = normalized.Recurrence.IntervalDays
			existing.MonthDay = normalized.Recurrence.MonthDay
			existing.SpecificDates = normalized.Recurrence.SpecificDates
			existing.EvenOdd = normalized.Recurrence.EvenOdd
			existing.StartsAt = normalized.Recurrence.StartsAt
			existing.EndsAt = normalized.Recurrence.EndsAt
			existing.UpdatedAt = now
			savedRec, updateErr := s.repo.UpdateRecurrence(ctx, existing)
			if updateErr != nil {
				return nil, fmt.Errorf("update recurrence: %w", updateErr)
			}
			updated.Recurrence = savedRec
		}
	} else {
		// Если recurrence не передан — удаляем расписание, если было.
		_ = s.repo.DeleteRecurrence(ctx, id)
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

// GenerateScheduledTasks — метод для планировщика.
// Для каждого активного расписания создаёт задачи на указанную дату,
// если они ещё не были созданы.
func (s *Service) GenerateScheduledTasks(ctx context.Context, date time.Time) error {
	date = truncateToDay(date)

	recurrences, err := s.repo.ListActiveRecurrences(ctx, date)
	if err != nil {
		return fmt.Errorf("list active recurrences: %w", err)
	}

	for _, rec := range recurrences {
		rec := rec // capture loop var

		if !rec.ShouldRunOn(date) {
			continue
		}

		// Загружаем шаблон.
		template, err := s.repo.GetByID(ctx, rec.TaskID)
		if err != nil {
			// Шаблон удалён — пропускаем.
			continue
		}

		now := s.now()
		child := &taskdomain.Task{
			Title:       template.Title,
			Description: template.Description,
			Status:      taskdomain.StatusNew,
			ScheduledAt: &date,
			IsTemplate:  false,
			TemplateID:  &template.ID,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		if _, err := s.repo.Create(ctx, child); err != nil {
			return fmt.Errorf("create scheduled task from template %d: %w", template.ID, err)
		}

		if err := s.repo.UpdateLastScheduledAt(ctx, rec.ID, date); err != nil {
			return fmt.Errorf("update last_scheduled_at for recurrence %d: %w", rec.ID, err)
		}
	}

	return nil
}

// --- helpers ---

func buildRecurrenceSettings(taskID int64, input *RecurrenceInput, now time.Time) *taskdomain.RecurrenceSettings {
	return &taskdomain.RecurrenceSettings{
		TaskID:        taskID,
		Type:          input.Type,
		IntervalDays:  input.IntervalDays,
		MonthDay:      input.MonthDay,
		SpecificDates: input.SpecificDates,
		EvenOdd:       input.EvenOdd,
		StartsAt:      input.StartsAt,
		EndsAt:        input.EndsAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		rec := &taskdomain.RecurrenceSettings{
			Type:          input.Recurrence.Type,
			IntervalDays:  input.Recurrence.IntervalDays,
			MonthDay:      input.Recurrence.MonthDay,
			SpecificDates: input.Recurrence.SpecificDates,
			EvenOdd:       input.Recurrence.EvenOdd,
			StartsAt:      input.Recurrence.StartsAt,
			EndsAt:        input.Recurrence.EndsAt,
		}
		if err := rec.Validate(); err != nil {
			return CreateInput{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
		}
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		rec := &taskdomain.RecurrenceSettings{
			Type:          input.Recurrence.Type,
			IntervalDays:  input.Recurrence.IntervalDays,
			MonthDay:      input.Recurrence.MonthDay,
			SpecificDates: input.Recurrence.SpecificDates,
			EvenOdd:       input.Recurrence.EvenOdd,
			StartsAt:      input.Recurrence.StartsAt,
			EndsAt:        input.Recurrence.EndsAt,
		}
		if err := rec.Validate(); err != nil {
			return UpdateInput{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
		}
	}

	return input, nil
}

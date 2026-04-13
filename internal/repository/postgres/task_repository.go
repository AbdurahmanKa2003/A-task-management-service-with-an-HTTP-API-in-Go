package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── Task CRUD ──────────────────────────────────────────────────────────────

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, scheduled_at, is_template, template_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, description, status, scheduled_at, is_template, template_id, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status,
		task.ScheduledAt, task.IsTemplate, task.TemplateID,
		task.CreatedAt, task.UpdatedAt,
	)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, is_template, template_id, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title       = $1,
			description = $2,
			status      = $3,
			scheduled_at = $4,
			is_template = $5,
			updated_at  = $6
		WHERE id = $7
		RETURNING id, title, description, status, scheduled_at, is_template, template_id, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status,
		task.ScheduledAt, task.IsTemplate, task.UpdatedAt, task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, is_template, template_id, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// ─── Recurrence ─────────────────────────────────────────────────────────────

func (r *Repository) CreateRecurrence(ctx context.Context, rec *taskdomain.RecurrenceSettings) (*taskdomain.RecurrenceSettings, error) {
	const query = `
		INSERT INTO recurrence_settings
			(task_id, type, interval_days, month_day, specific_dates, even_odd, starts_at, ends_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, task_id, type, interval_days, month_day, specific_dates, even_odd,
		          starts_at, ends_at, last_scheduled_at, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query,
		rec.TaskID, rec.Type, rec.IntervalDays, rec.MonthDay,
		datesToPgArray(rec.SpecificDates), evenOddToPtr(rec.EvenOdd),
		rec.StartsAt, rec.EndsAt, rec.CreatedAt, rec.UpdatedAt,
	)
	return scanRecurrence(row)
}

func (r *Repository) GetRecurrenceByTaskID(ctx context.Context, taskID int64) (*taskdomain.RecurrenceSettings, error) {
	const query = `
		SELECT id, task_id, type, interval_days, month_day, specific_dates, even_odd,
		       starts_at, ends_at, last_scheduled_at, created_at, updated_at
		FROM recurrence_settings
		WHERE task_id = $1
	`

	row := r.pool.QueryRow(ctx, query, taskID)
	found, err := scanRecurrence(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return found, nil
}

func (r *Repository) UpdateRecurrence(ctx context.Context, rec *taskdomain.RecurrenceSettings) (*taskdomain.RecurrenceSettings, error) {
	const query = `
		UPDATE recurrence_settings
		SET type           = $1,
			interval_days  = $2,
			month_day      = $3,
			specific_dates = $4,
			even_odd       = $5,
			starts_at      = $6,
			ends_at        = $7,
			updated_at     = $8
		WHERE id = $9
		RETURNING id, task_id, type, interval_days, month_day, specific_dates, even_odd,
		          starts_at, ends_at, last_scheduled_at, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query,
		rec.Type, rec.IntervalDays, rec.MonthDay,
		datesToPgArray(rec.SpecificDates), evenOddToPtr(rec.EvenOdd),
		rec.StartsAt, rec.EndsAt, rec.UpdatedAt, rec.ID,
	)
	updated, err := scanRecurrence(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return updated, nil
}

func (r *Repository) DeleteRecurrence(ctx context.Context, taskID int64) error {
	const query = `DELETE FROM recurrence_settings WHERE task_id = $1`
	_, err := r.pool.Exec(ctx, query, taskID)
	return err
}

// ListActiveRecurrences возвращает все расписания, для которых:
//   - ends_at IS NULL OR ends_at >= date
//   - last_scheduled_at IS NULL OR last_scheduled_at < date  (ещё не генерировали сегодня)
func (r *Repository) ListActiveRecurrences(ctx context.Context, date time.Time) ([]taskdomain.RecurrenceSettings, error) {
	const query = `
		SELECT id, task_id, type, interval_days, month_day, specific_dates, even_odd,
		       starts_at, ends_at, last_scheduled_at, created_at, updated_at
		FROM recurrence_settings
		WHERE (ends_at IS NULL OR ends_at >= $1)
		  AND (last_scheduled_at IS NULL OR last_scheduled_at < $1)
	`

	rows, err := r.pool.Query(ctx, query, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]taskdomain.RecurrenceSettings, 0)
	for rows.Next() {
		rec, err := scanRecurrence(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *rec)
	}

	return result, rows.Err()
}

func (r *Repository) UpdateLastScheduledAt(ctx context.Context, recurrenceID int64, date time.Time) error {
	const query = `UPDATE recurrence_settings SET last_scheduled_at = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, date, recurrenceID)
	return err
}

// ─── scanners ───────────────────────────────────────────────────────────────

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.ScheduledAt,
		&task.IsTemplate,
		&task.TemplateID,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)

	return &task, nil
}

func scanRecurrence(scanner taskScanner) (*taskdomain.RecurrenceSettings, error) {
	var (
		rec          taskdomain.RecurrenceSettings
		recType      string
		evenOddStr   *string
		specificDates []time.Time
	)

	if err := scanner.Scan(
		&rec.ID,
		&rec.TaskID,
		&recType,
		&rec.IntervalDays,
		&rec.MonthDay,
		&specificDates,
		&evenOddStr,
		&rec.StartsAt,
		&rec.EndsAt,
		&rec.LastScheduledAt,
		&rec.CreatedAt,
		&rec.UpdatedAt,
	); err != nil {
		return nil, err
	}

	rec.Type = taskdomain.RecurrenceType(recType)
	rec.SpecificDates = specificDates

	if evenOddStr != nil {
		v := taskdomain.EvenOddType(*evenOddStr)
		rec.EvenOdd = &v
	}

	return &rec, nil
}

// ─── helpers ────────────────────────────────────────────────────────────────

func datesToPgArray(dates []time.Time) []time.Time {
	if dates == nil {
		return []time.Time{}
	}
	return dates
}

func evenOddToPtr(v *taskdomain.EvenOddType) *string {
	if v == nil {
		return nil
	}
	s := string(*v)
	return &s
}

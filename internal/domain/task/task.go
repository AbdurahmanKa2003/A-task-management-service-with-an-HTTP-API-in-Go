package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// IsTemplate — если true, задача является шаблоном и не является
	// реальной рабочей задачей. По ней планировщик создаёт копии.
	IsTemplate bool   `json:"is_template"`
	TemplateID *int64 `json:"template_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Recurrence заполняется только для шаблонных задач.
	Recurrence *RecurrenceSettings `json:"recurrence,omitempty"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

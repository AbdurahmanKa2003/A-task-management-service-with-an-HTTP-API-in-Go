package task

import (
	"context"
	"log/slog"
	"time"
)

// Scheduler запускает GenerateScheduledTasks каждый день в начале суток (UTC).
type Scheduler struct {
	service *Service
	logger  *slog.Logger
}

func NewScheduler(service *Service, logger *slog.Logger) *Scheduler {
	return &Scheduler{
		service: service,
		logger:  logger,
	}
}

// Run блокирует горутину и запускает генерацию задач раз в сутки.
// Завершается, когда ctx отменён.
func (s *Scheduler) Run(ctx context.Context) {
	s.logger.Info("task scheduler started")

	// Первый прогон — сразу при старте.
	s.run(ctx)

	for {
		next := nextMidnightUTC()
		timer := time.NewTimer(time.Until(next))

		select {
		case <-ctx.Done():
			timer.Stop()
			s.logger.Info("task scheduler stopped")
			return
		case <-timer.C:
			s.run(ctx)
		}
	}
}

func (s *Scheduler) run(ctx context.Context) {
	today := truncateToDay(time.Now().UTC())
	s.logger.Info("generating scheduled tasks", "date", today.Format("2006-01-02"))

	if err := s.service.GenerateScheduledTasks(ctx, today); err != nil {
		s.logger.Error("generate scheduled tasks", "error", err)
	}
}

func nextMidnightUTC() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
}

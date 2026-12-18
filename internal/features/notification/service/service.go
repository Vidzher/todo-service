package notification_service

import (
	"context"
	"sync"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	"go.uber.org/zap"
)

type SentTasks map[int]struct{}

type NotificationService struct {
	tRepo     TaskRepository
	mailer    Mailer
	sentTasks SentTasks
	*core_logger.Logger

	mu sync.Mutex
}

type TaskRepository interface {
	DueTime(ctx context.Context, from time.Time, to time.Time) ([]domain_task.Task, error)
}

type Mailer interface {
	Send(ctx context.Context, tasks <-chan []domain_task.Task)
}

func NewNotificationService(
	tRepo TaskRepository,
	mailer Mailer,
	logger *core_logger.Logger,
) *NotificationService {
	return &NotificationService{
		tRepo:     tRepo,
		mailer:    mailer,
		sentTasks: make(SentTasks),
		mu:        sync.Mutex{},
		Logger:    logger,
	}
}

func (s *NotificationService) Run(ctx context.Context) {
	tasksCh := make(chan []domain_task.Task)

	ticker := time.NewTicker(time.Minute)
	defer func() {
		ticker.Stop()
		close(tasksCh)
	}()

	go func() {
		s.Logger.Info("notification serice started")

		for {
			select {
			case <-ctx.Done():
				return

			case now := <-ticker.C:
				tasks, err := s.tRepo.DueTime(ctx, now, now.Add(time.Hour))
				if err != nil {
					s.Logger.Error("failed to fetch tasks", zap.Error(err))
					continue
				}

				tasks = s.filterBySent(tasks)
				if len(tasks) == 0 {
					s.Logger.Info("tasks not found")
					continue
				}

				tasksCh <- tasks
				s.Logger.Info("tasks sent to pool")
			}
		}
	}()

	s.mailer.Send(ctx, tasksCh)
}

func (s *NotificationService) filterBySent(tasks []domain_task.Task) []domain_task.Task {
	filtered := make([]domain_task.Task, 0, len(tasks))

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, task := range tasks {
		_, ok := s.sentTasks[task.ID]
		if !ok {
			filtered = append(filtered, task)
			s.sentTasks[task.ID] = struct{}{}
		}
	}

	return filtered
}

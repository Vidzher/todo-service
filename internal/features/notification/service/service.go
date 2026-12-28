package notification_service

import (
	"context"
	"sync"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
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
	DueTime(
		ctx context.Context,
		userID domain_user.UserID,
		from time.Time,
		to time.Time,
	) ([]domain_task.Task, error)
}

type Mailer interface {
	Send(task <-chan domain_task.Task, sent chan<- domain_task.Task)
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

// TODO: fix userID
func (s *NotificationService) Run(ctx context.Context, duration time.Duration) {
	taskCh := make(chan domain_task.Task)
	sentCh := make(chan domain_task.Task)

	ticker := time.NewTicker(duration)
	defer func() {
		ticker.Stop()
		close(taskCh)
	}()

	s.Logger.Info("notification serice started")

	go s.mailer.Send(taskCh, sentCh)

	for {
		select {
		case <-ctx.Done():
			return

		case now := <-ticker.C:
			tasks, err := s.tRepo.DueTime(ctx, 0, now, now.Add(time.Hour))
			if err != nil {
				s.Logger.Error("failed to fetch tasks", zap.Error(err))
				continue
			}

			tasks = s.filterBySent(tasks)
			if len(tasks) == 0 {
				s.Logger.Info("tasks not found")
				continue
			}

			for _, task := range tasks {
				taskCh <- task

			}

			select {
			case <-ctx.Done():
				return

			case task := <-sentCh:
				s.mu.Lock()
				s.sentTasks[task.ID] = struct{}{}
				s.mu.Unlock()
			}
		}
	}
}

func (s *NotificationService) filterBySent(tasks []domain_task.Task) []domain_task.Task {
	filtered := make([]domain_task.Task, 0, len(tasks))

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, task := range tasks {
		if _, ok := s.sentTasks[task.ID]; !ok {
			filtered = append(filtered, task)
		}
	}

	return filtered
}

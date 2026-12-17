package notification_service

import (
	"context"
	"fmt"
	"sync"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type SentTasks map[int]struct{}

type NotificationService struct {
	tRepo     TaskRepository
	mailer    Mailer
	sentTasks SentTasks

	mu sync.Mutex
}

type TaskRepository interface {
	DueTime(ctx context.Context, from time.Time, to time.Time) ([]domain_task.Task, error)
}

type Mailer interface {
	Send(ctx context.Context, tasks <-chan []domain_task.Task)
}

func NewNotificationService(tRepo TaskRepository, mailer Mailer) *NotificationService {
	return &NotificationService{
		tRepo:     tRepo,
		mailer:    mailer,
		sentTasks: make(SentTasks),
		mu:        sync.Mutex{},
	}
}

func (s *NotificationService) Run(ctx context.Context) error {
	tasksCh := make(chan []domain_task.Task)
	errCh := make(chan error)

	ticker := time.NewTicker(time.Minute)
	defer func() {
		ticker.Stop()
		close(tasksCh)
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return

			case now := <-ticker.C:
				fmt.Println("looking for tasks...")
				tasks, err := s.tRepo.DueTime(ctx, now, now.Add(time.Hour))
				if err != nil {
					errCh <- err
					continue
				}

				tasks = s.filterBySent(tasks)
				if len(tasks) == 0 {
					fmt.Println("tasks not found")
					continue
				}

				tasksCh <- tasks
				fmt.Println("tasks was sent to channel")
			}
		}
	}()

	s.mailer.Send(ctx, tasksCh)

	return <-errCh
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

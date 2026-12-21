package task_service

import (
	"context"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskService struct {
	tRepo TaskRepository
}

type TaskRepository interface {
	Add(ctx context.Context, task domain_task.Task) (domain_task.Task, error)
	List(ctx context.Context, opts ...domain_task.ListOptions) ([]domain_task.Task, error)
	Done(ctx context.Context, taskID int) error
	Delete(ctx context.Context, taskID int) error
	DueTime(ctx context.Context, from time.Time, to time.Time) ([]domain_task.Task, error)
}

func NewTaskService(tRepo TaskRepository) *TaskService {
	return &TaskService{tRepo: tRepo}
}

func (s *TaskService) Add(
	ctx context.Context,
	title string,
	priority domain_task.Priority,
	deadline time.Time,
) (domain_task.Task, error) {
	task := domain_task.NewTask(title, deadline, priority)

	task, err := s.tRepo.Add(ctx, task)
	if err != nil {
		return domain_task.Task{}, err
	}

	return task, nil
}

func (s *TaskService) List(ctx context.Context, col, sortdir, condition string) ([]domain_task.Task, error) {
	var opts []domain_task.ListOptions
	opts = append(opts, domain_task.WithSort(col, sortdir))
	opts = append(opts, domain_task.WithFilter(col, condition))

	return s.tRepo.List(ctx, opts...)
}

func (s *TaskService) Done(ctx context.Context, taskID int) error {
	return s.tRepo.Done(ctx, taskID)
}

func (s *TaskService) Delete(ctx context.Context, taskID int) error {
	return s.tRepo.Delete(ctx, taskID)
}

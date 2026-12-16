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
	Add(task domain_task.Task) (domain_task.Task, error)
	List(opts ...domain_task.ListOptions) ([]domain_task.Task, error)
	Done(taskID int) error
	Delete(taskID int) error
	DueTime(ctx context.Context, from time.Time, to time.Time) ([]domain_task.Task, error)
}

func NewTaskService(tRepo TaskRepository) *TaskService {
	return &TaskService{tRepo: tRepo}
}

func (s *TaskService) Add(
	title string,
	priority domain_task.Priority,
	deadline time.Time,
) (domain_task.Task, error) {
	task := domain_task.NewTask(title, deadline, priority)

	task, err := s.tRepo.Add(task)
	if err != nil {
		return domain_task.Task{}, err
	}

	return task, nil
}

func (s *TaskService) List(col, sortdir, condition string) ([]domain_task.Task, error) {
	var opts []domain_task.ListOptions
	opts = append(opts, domain_task.WithSort(col, sortdir))
	opts = append(opts, domain_task.WithFilter(col, condition))

	return s.tRepo.List(opts...)
}

func (s *TaskService) Done(taskID int) error {
	return s.tRepo.Done(taskID)
}

func (s *TaskService) Delete(taskID int) error {
	return s.tRepo.Delete(taskID)
}

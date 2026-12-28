package task_service

import (
	"context"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

type TaskService struct {
	tRepo    TaskRepository
	importer TaskImporter
}

type TaskRepository interface {
	Add(ctx context.Context, userID domain_user.UserID, task domain_task.Task) (domain_task.Task, error)
	List(
		ctx context.Context,
		userID domain_user.UserID,
		opts ...domain_task.ListOptions,
	) ([]domain_task.Task, error)
	Done(ctx context.Context, userID domain_user.UserID, taskID int) error
	Delete(ctx context.Context, userID domain_user.UserID, taskID int) error
	DueTime(ctx context.Context, userID domain_user.UserID, from time.Time, to time.Time) ([]domain_task.Task, error)
	Import(ctx context.Context, userID domain_user.UserID, data []domain_task.Task) ([]domain_task.Task, error)
}

type TaskImporter interface {
	Import(ctx context.Context, urls []string) ([]domain_task.Task, error)
}

func NewTaskService(tRepo TaskRepository, importer TaskImporter) *TaskService {
	return &TaskService{tRepo: tRepo, importer: importer}
}

func (s *TaskService) Add(ctx context.Context, userID domain_user.UserID, task domain_task.Task) (domain_task.Task, error) {
	if err := task.Validate(); err != nil {
		return domain_task.Task{}, err
	}

	task, err := s.tRepo.Add(ctx, userID, task)
	if err != nil {
		return domain_task.Task{}, err
	}

	return task, nil
}

func (s *TaskService) List(
	ctx context.Context,
	userID domain_user.UserID,
	col, sortdir, condition string,
) ([]domain_task.Task, error) {
	var opts []domain_task.ListOptions
	opts = append(opts, domain_task.WithSort(col, sortdir))
	opts = append(opts, domain_task.WithFilter(col, condition))

	return s.tRepo.List(ctx, userID, opts...)
}

func (s *TaskService) Done(ctx context.Context, userID domain_user.UserID, taskID int) error {
	return s.tRepo.Done(ctx, userID, taskID)
}

func (s *TaskService) Delete(ctx context.Context, userID domain_user.UserID, taskID int) error {
	return s.tRepo.Delete(ctx, userID, taskID)
}

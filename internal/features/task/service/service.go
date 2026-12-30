package task_service

import (
	"context"
	"time"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

type TaskService struct {
	tRepo    TaskRepository
	importer TaskImporter
}

type TaskRepository interface {
	Add(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		task domain_task.Task,
	) (domain_task.Task, error)
	List(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		limit, offset int,
	) ([]domain_task.Task, error)
	Done(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		taskID int,
	) error
	Delete(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		taskID int,
	) error
	DueTime(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		from, to time.Time,
	) ([]domain_task.Task, error)
	Import(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		data []domain_task.Task,
	) ([]domain_task.Task, error)
}

type TaskImporter interface {
	Import(ctx context.Context, urls []string) ([]domain_task.Task, error)
}

func NewTaskService(tRepo TaskRepository, importer TaskImporter) *TaskService {
	return &TaskService{tRepo: tRepo, importer: importer}
}

func (s *TaskService) List(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
	limit, offset int,
) ([]domain_task.Task, error) {
	return s.tRepo.List(ctx, listID, userID, limit, offset)
}

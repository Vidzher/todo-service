package task_handler_cobra

import (
	"context"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskHandler struct {
	tService TaskService
}

type TaskService interface {
	Add(
		ctx context.Context,
		title string,
		priority domain_task.Priority,
		deadline time.Time,
	) (domain_task.Task, error)
	List(ctx context.Context, col, sortdir, condition string) ([]domain_task.Task, error)
	Done(ctx context.Context, taskID int) error
	Delete(ctx context.Context, taskID int) error
}

func NewTaskHandler(tService TaskService) *TaskHandler {
	return &TaskHandler{tService: tService}
}

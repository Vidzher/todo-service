package task_handler_cobra

import (
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskHandler struct {
	tService TaskService
}

type TaskService interface {
	Add(
		title string,
		priority domain_task.Priority,
		deadline time.Time,
	) (domain_task.Task, error)
	List(col, sortdir, condition string) ([]domain_task.Task, error)
	Done(taskID int) error
	Delete(taskID int) error
}

func NewTaskHandler(tService TaskService) *TaskHandler {
	return &TaskHandler{tService: tService}
}

package cobra_handler

import (
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type CobraHandler struct {
	manager TaskManager
}

type TaskManager interface {
	Add(
		title string,
		priority domain_task.Priority,
		deadline time.Time,
	) error
	List(col, sortdir, condition string) ([]domain_task.Task, error)
	Done(taskID int) error
	Delete(taskID int) error
}

func NewCobraHandler(manager TaskManager) *CobraHandler {
	return &CobraHandler{manager: manager}
}

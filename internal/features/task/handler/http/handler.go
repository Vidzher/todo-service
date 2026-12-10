package task_handler_http

import (
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	"github.com/Vidzher/todo-service/internal/pagination"
)

type TaskHandler struct {
	tService TaskService
}

type TaskService interface {
	Add(
		title string,
		priority domain_task.Priority,
		deadline time.Time,
	) error
	List(col, sortdir, condition string) ([]domain_task.Task, error)
	ListPage(
		col, sortdir, condition string,
		limit, offset int,
	) (pagination.Page[domain_task.Task], error)
}

func NewTaskHandler(tService TaskService) *TaskHandler {
	return &TaskHandler{tService: tService}
}

func (h *TaskHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  "POST",
			Path:    "/task",
			Handler: h.CreateTask,
		},
		{
			Method:  "GET",
			Path:    "/tasks",
			Handler: h.GetTasks,
		},
	}

}

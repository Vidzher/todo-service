package task_handler_http

import (
	"net/http"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	"github.com/Vidzher/todo-service/internal/pagination"
	"github.com/go-playground/validator/v10"
)

type TaskHandler struct {
	tService TaskService

	*validator.Validate
}

type TaskService interface {
	// TODO: return created record
	Add(
		title string,
		priority domain_task.Priority,
		deadline time.Time,
	) (domain_task.Task, error)
	// TODO: change way to pass args
	ListPage(
		col, sortdir, condition string,
		limit, offset int,
	) (pagination.Page[domain_task.Task], error)
	Delete(taskID int) error
	Done(taskID int) error
}

func NewTaskHandler(tService TaskService, validate *validator.Validate) *TaskHandler {
	return &TaskHandler{tService: tService, Validate: validate}
}

func (h *TaskHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/task",
			Handler: h.CreateTask,
		},
		{
			Method:  http.MethodGet,
			Path:    "/tasks",
			Handler: h.GetTasks,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/task/{id}",
			Handler: h.DoneTask,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/task/{id}",
			Handler: h.DeleteTask,
		},
	}

}

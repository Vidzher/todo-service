package task_handler_http

import (
	"context"
	"net/http"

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
	Add(ctx context.Context, userID int, task domain_task.Task) (domain_task.Task, error)
	// TODO: change way to pass args
	ListPage(
		ctx context.Context,
		userID int,
		col, sortdir, condition string,
		limit, offset int,
	) (pagination.Page[domain_task.Task], error)
	Delete(ctx context.Context, userID int, taskID int) error
	Done(ctx context.Context, userID int, taskID int) error
	ImportTasks(ctx context.Context, userID int, urls []string) ([]domain_task.Task, error)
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
		{
			Method:  http.MethodPost,
			Path:    "/tasks/import",
			Handler: h.ImportTasks,
		},
	}

}

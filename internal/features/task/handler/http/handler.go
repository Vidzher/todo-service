package task_handler_http

import (
	"context"
	"net/http"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	"github.com/Vidzher/todo-service/internal/pagination"
	"github.com/go-playground/validator/v10"
)

type TaskHandler struct {
	tService TaskService

	*validator.Validate
}

type TaskService interface {
	Add(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		task domain_task.Task,
	) (domain_task.Task, error)
	// TODO: change way to pass args
	ListPage(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		col, sortdir, condition string,
		limit, offset int,
	) (pagination.Page[domain_task.Task], error)
	Delete(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		taskID int,
	) error
	Done(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		taskID int,
	) error
	ImportTasks(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
		urls []string,
	) ([]domain_task.Task, error)
}

func NewTaskHandler(tService TaskService, validate *validator.Validate) *TaskHandler {
	return &TaskHandler{tService: tService, Validate: validate}
}

func (h *TaskHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/lists/{listID}/tasks",
			Handler: h.CreateTask,
		},
		{
			Method:  http.MethodGet,
			Path:    "/lists/{listID}/tasks",
			Handler: h.GetTasks,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/lists/{listID}/task/{taskID}",
			Handler: h.DoneTask,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/lists/{listID}/task/{taskID}",
			Handler: h.DeleteTask,
		},
		{
			Method:  http.MethodPost,
			Path:    "/lists/{listID}/tasks/import",
			Handler: h.ImportTasks,
		},
	}

}

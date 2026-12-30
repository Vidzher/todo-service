package task_handler_http

import (
	"errors"
	"net/http"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_http_utils "github.com/Vidzher/todo-service/internal/core/http/utils"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

type GetTasksResponse []domain_task.Task

func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	userID := domain_user.FromContext(ctx).ID
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	listID, err := core_http_utils.GetIntPathValue(r, "listID")
	if err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"failed to get path values",
			err,
		)
		return
	}

	col := core_http_utils.GetStringQueryParam(r, "col")
	sortdir := core_http_utils.GetStringQueryParam(r, "sortdir")
	cond := core_http_utils.GetStringQueryParam(r, "cond")

	limit, err := core_http_utils.GetIntQueryParam(r, "limit")
	if err != nil {
		responseHandler.ErrorResponse(http.StatusBadRequest,
			"invalid param",
			err,
		)
		return
	}
	offset, err := core_http_utils.GetIntQueryParam(r, "offset")
	if err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"invalid param",
			err,
		)
		return
	}

	tasks, err := h.tService.ListPage(
		ctx,
		domain_list.ListID(listID),
		userID,
		col,
		sortdir,
		cond,
		limit,
		offset,
	)
	if err != nil {
		if !errors.Is(err, core_errors.ErrInvalidArgs) {
			responseHandler.ErrorResponse(
				http.StatusInternalServerError,
				"get tasks",
				err,
			)
			return
		}

		responseHandler.ErrorResponse(http.StatusBadRequest, "get tasks", err)
		return
	}

	responseHandler.JSONResponse(tasks, http.StatusOK)
}

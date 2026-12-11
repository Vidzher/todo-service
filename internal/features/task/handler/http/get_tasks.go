package task_handler_http

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

type GetTasksResponse []domain_task.Task

func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	col := getStringQueryParam(r, "col")
	sortdir := getStringQueryParam(r, "sortdir")
	cond := getStringQueryParam(r, "cond")

	limit, err := getIntQueryParam(r, "limit")
	if err != nil {
		responseHandler.ErrorResponse(http.StatusBadRequest,
			"invalid param",
			err,
		)
		return
	}
	offset, err := getIntQueryParam(r, "offset")
	if err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"invalid param",
			err,
		)
		return
	}

	tasks, err := h.tService.ListPage(col, sortdir, cond, limit, offset)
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
	}

	responseHandler.JSONResponse(tasks, http.StatusOK)
}

func getIntQueryParam(r *http.Request, key string) (int, error) {
	query := r.URL.Query()
	raw := query.Get(key)
	param, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %s parameter: %w\n", key, err)
	}

	return param, nil
}

func getStringQueryParam(r *http.Request, key string) string {
	query := r.URL.Query()
	return query.Get(key)
}

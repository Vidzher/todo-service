package task_handler_http

import (
	"errors"
	"net/http"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_http_utils "github.com/Vidzher/todo-service/internal/core/http/utils"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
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

	taskID, err := core_http_utils.GetIntPathValue(r, "taskID")
	if err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"failed to get path values",
			err,
		)
		return
	}

	if err := h.tService.Delete(ctx, domain_list.ListID(listID), userID, taskID); err != nil {
		var code int
		if errors.Is(err, core_errors.ErrNotFound) {
			code = http.StatusNotFound
		} else {
			code = http.StatusBadRequest
		}

		responseHandler.ErrorResponse(code, "delete task", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

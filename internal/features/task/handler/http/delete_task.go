package task_handler_http

import (
	"errors"
	"net/http"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_http_utils "github.com/Vidzher/todo-service/internal/core/http/utils"
)

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	responseHandler := core_http_response.NewHTTPResponseHandler(w)

	taskID, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"failed to get path values",
			err,
		)
		return
	}

	if err := h.tService.Delete(taskID); err != nil {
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

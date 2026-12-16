package task_handler_http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

type CreateTaskRequest struct {
	Title    string               `json:"title" validate:"required,min=1,max=50"`
	Priority domain_task.Priority `json:"priority" validate:"omitempty"`
	Deadline time.Time            `json:"deadline" validate:"required"`
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseHandler.ErrorResponse(
			http.StatusInternalServerError,
			"cannot decode json",
			err,
		)
		return
	}

	task, err := h.tService.Add(req.Title, req.Priority, req.Deadline)
	if err != nil {
		if !errors.Is(err, core_errors.ErrInvalidArgs) {
			responseHandler.ErrorResponse(
				http.StatusInternalServerError,
				"add task",
				err,
			)
			return
		}

		responseHandler.ErrorResponse(http.StatusBadRequest, "create task", err)
	}

	responseHandler.JSONResponse(task, http.StatusCreated)
}

package task_handler_http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_http_utils "github.com/Vidzher/todo-service/internal/core/http/utils"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	task_handler "github.com/Vidzher/todo-service/internal/features/task/handler"
	"github.com/go-playground/validator/v10"
)

type CreateTaskRequest struct {
	Title    string                   `json:"title" validate:"required,min=1,max=50"`
	Priority domain_task.PriorityEnum `json:"priority" validate:"gte=1,lte=3"`
	Deadline time.Time                `json:"deadline" validate:"required"`
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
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

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseHandler.ErrorResponse(
			http.StatusInternalServerError,
			"cannot decode json",
			err,
		)
		return
	}

	if err := h.validateRequest(req); err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"validation error",
			err,
		)
		return
	}

	t := domain_task.NewTask(req.Title, req.Deadline, req.Priority)

	task, err := h.tService.Add(ctx, domain_list.ListID(listID), userID, t)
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

	responseHandler.JSONResponse(task_handler.ToDTO(task), http.StatusCreated)
}

func (h *TaskHandler) validateRequest(req CreateTaskRequest) error {
	if err := h.Validate.Struct(req); err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}

		var errs []error
		for _, err := range validationErrors {
			errs = append(errs, fmt.Errorf("field %s is %s", err.Field(), err.Tag()))
		}

		return errors.Join(errs...)
	}

	if req.Deadline.Before(time.Now()) {
		return fmt.Errorf("%w: deadline %v is exceeded", core_errors.ErrInvalidArgs, req.Deadline)
	}

	return nil
}

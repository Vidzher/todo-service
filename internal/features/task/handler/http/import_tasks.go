package task_handler_http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_http_utils "github.com/Vidzher/todo-service/internal/core/http/utils"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	task_handler "github.com/Vidzher/todo-service/internal/features/task/handler"
	"github.com/go-playground/validator/v10"
)

type ImportTasksRequest struct {
	URLs []string `json:"urls" validate:"required,min=1,unique,dive,required,http_url"`
}

func (h *TaskHandler) ImportTasks(w http.ResponseWriter, r *http.Request) {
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

	var req ImportTasksRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseHandler.ErrorResponse(
			http.StatusInternalServerError,
			"cannot decode json",
			err,
		)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			responseHandler.ErrorResponse(
				http.StatusBadRequest,
				"validation error",
				err,
			)
			return
		}

		var errs []error
		for _, err := range validationErrors {
			errs = append(errs, fmt.Errorf("field %s is %s", err.Field(), err.Tag()))
		}

		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"validation error",
			errors.Join(errs...),
		)
		return
	}

	data, err := h.tService.ImportTasks(ctx, domain_list.ListID(listID), userID, req.URLs)
	if err != nil {
		if errors.Is(err, core_errors.ErrTimeout) {
			responseHandler.ErrorResponse(
				http.StatusRequestTimeout,
				"request timeout",
				err,
			)
			return
		}

		if errors.Is(err, core_errors.ErrInvalidArgs) {
			responseHandler.ErrorResponse(
				http.StatusBadRequest,
				"validation error",
				err,
			)
			return
		}

		responseHandler.ErrorResponse(
			http.StatusInternalServerError,
			"something went wrong",
			err,
		)
		return
	}

	var tasks []task_handler.TaskDTO
	for _, d := range data {
		tasks = append(tasks, task_handler.ToDTO(d))
	}

	responseHandler.JSONResponse(tasks, http.StatusCreated)
}

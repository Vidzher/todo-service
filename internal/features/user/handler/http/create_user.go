package user_handler_http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	"github.com/go-playground/validator/v10"
)

type CreateUserRequest struct {
	Name  string `json:"name" validate:"required,min=3,max=20"`
	Email string `json:"email" validate:"required,email"`
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	var req CreateUserRequest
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

	user, err := h.uService.Create(ctx, req.Name, req.Email)
	if err != nil {
		if !errors.Is(err, core_errors.ErrInvalidArgs) {
			responseHandler.ErrorResponse(
				http.StatusInternalServerError,
				"create user",
				err,
			)
			return
		}

		responseHandler.ErrorResponse(http.StatusBadRequest, "create user", err)
		return
	}

	responseHandler.JSONResponse(user, http.StatusCreated)
}

func (h *UserHandler) validateRequest(req CreateUserRequest) error {
	if err := h.Validate.Struct(req); err != nil {
		var errs []error
		for _, err := range err.(validator.ValidationErrors) {
			errs = append(errs, fmt.Errorf("field %s is %s", err.Field(), err.Tag()))
		}

		return errors.Join(errs...)
	}

	return nil
}

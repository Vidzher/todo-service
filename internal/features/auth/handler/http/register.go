package auth_handler_http

import (
	"encoding/json"
	"errors"
	"net/http"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=3,max=20"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=24"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	var req RegisterRequest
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

	user, err := h.aService.Register(ctx, req.Name, req.Email, req.Password)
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

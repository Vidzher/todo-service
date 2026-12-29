package auth_handler_http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=24"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	var req LoginRequest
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
			"validatione error",
			err,
		)
		return
	}

	user, err := h.aService.Login(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			responseHandler.ErrorResponse(
				http.StatusNotFound,
				"user not found",
				err,
			)
			return
		}

		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"invalid credentials",
			err,
		)
		return
	}

	cookie := &http.Cookie{
		Name:     "user-id",
		Value:    user.ID.ToString(),
		Path:     "/",
		MaxAge:   3600,
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, cookie)

	responseHandler.JSONResponse(user, http.StatusOK)
}

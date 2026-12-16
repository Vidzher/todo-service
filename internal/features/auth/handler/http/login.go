package auth_handler_http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	"github.com/go-playground/validator/v10"
)

type LoginRequest struct {
	Email string `json:"email" validate:"required,email"`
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

	user, err := h.aService.Login(ctx, req.Email)
	if err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"invalid credentials",
			err,
		)
		return
	}

	cookie := &http.Cookie{
		Name:     "user-id",
		Value:    strconv.Itoa(user.ID),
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

func (h *AuthHandler) validateRequest(req LoginRequest) error {
	if err := h.Validate.Struct(req); err != nil {
		var errs []error
		for _, err := range err.(validator.ValidationErrors) {
			errs = append(errs, fmt.Errorf("field %s is %s", err.Field(), err.Tag()))
		}

		return errors.Join(errs...)
	}

	return nil
}

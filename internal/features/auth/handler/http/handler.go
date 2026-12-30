package auth_handler_http

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	aService AuthService

	*validator.Validate
}

type AuthService interface {
	Login(ctx context.Context, email, password string) (domain_user.User, error)
	Register(ctx context.Context, name, email, password string) (domain_user.User, error)
}

func NewAuthHandler(aService AuthService, validator *validator.Validate) *AuthHandler {
	return &AuthHandler{aService: aService, Validate: validator}
}

func (h *AuthHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/auth/login",
			Handler: h.Login,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/register",
			Handler: h.Register,
		},
	}
}

func (h *AuthHandler) validateRequest(req any) error {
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

	return nil
}

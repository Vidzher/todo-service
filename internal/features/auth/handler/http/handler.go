package auth_handler_http

import (
	"context"
	"net/http"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
)

type AuthHandler struct {
	aService AuthService
}

type AuthService interface {
	Login(ctx context.Context, email string) (domain_user.User, error)
}

func NewAuthHandler(aService AuthService) *AuthHandler {
	return &AuthHandler{aService: aService}
}

func (h *AuthHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/login",
			Handler: h.Login,
		},
	}
}

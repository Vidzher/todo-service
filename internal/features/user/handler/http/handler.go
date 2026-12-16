package user_handler_http

import (
	"context"
	"net/http"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	"github.com/Vidzher/todo-service/internal/pagination"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	uService UserService

	*validator.Validate
}

type UserService interface {
	Create(ctx context.Context, name, email string) (domain_user.User, error)
	List(ctx context.Context, limit, offset int) (pagination.Page[domain_user.User], error)
}

func NewUserHandler(uService UserService, validator *validator.Validate) *UserHandler {
	return &UserHandler{uService: uService, Validate: validator}
}

func (h *UserHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/user",
			Handler: h.CreateUser,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users",
			Handler: h.GetUsers,
		},
	}
}

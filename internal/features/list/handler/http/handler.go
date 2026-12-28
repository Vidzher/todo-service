package list_handler

import (
	"context"
	"net/http"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	"github.com/Vidzher/todo-service/internal/pagination"
	"github.com/go-playground/validator/v10"
)

type ListHandler struct {
	lService ListService

	*validator.Validate
}

type ListService interface {
	Create(ctx context.Context, list domain_list.List, userID domain_user.UserID) (domain_list.List, error)
	FindOne(ctx context.Context, listID domain_list.ListID) (domain_list.List, error)
	FindAll(ctx context.Context, limit, offset int) (pagination.Page[domain_list.List], error)
	Delete(ctx context.Context, listID domain_list.ListID) error
}

func NewListHandler(lService ListService, validate *validator.Validate) *ListHandler {
	return &ListHandler{lService: lService, Validate: validate}
}

func (h *ListHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method: http.MethodPost,
			Path:   "/lists/new",
		},
		{
			Method: http.MethodGet,
			Path:   "/lists/{id}",
		},
		{
			Method: http.MethodGet,
			Path:   "/lists",
		},
		{
			Method: http.MethodDelete,
			Path:   "/lists/{id}",
		},
	}
}

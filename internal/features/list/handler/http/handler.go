package list_handler_http

import (
	"context"
	"errors"
	"fmt"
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
	Create(
		ctx context.Context,
		list domain_list.List,
	) (domain_list.List, error)
	FindOne(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
	) (domain_list.List, error)
	FindAll(
		ctx context.Context,
		userID domain_user.UserID,
		limit, offset int,
	) (pagination.Page[domain_list.List], error)
	Delete(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
	) error
}

func NewListHandler(lService ListService, validate *validator.Validate) *ListHandler {
	return &ListHandler{lService: lService, Validate: validate}
}

func (h *ListHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/lists/new",
			Handler: h.Create,
		},
		{
			Method:  http.MethodGet,
			Path:    "/lists/{id}",
			Handler: h.FindOne,
		},
		{
			Method:  http.MethodGet,
			Path:    "/lists",
			Handler: h.FindAll,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/lists/{id}",
			Handler: h.Delete,
		},
	}
}

func (h *ListHandler) validateRequest(req any) error {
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

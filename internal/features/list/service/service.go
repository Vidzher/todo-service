package list_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

type ListService struct {
	lRepo ListRepository
}

type ListRepository interface {
	Create(
		ctx context.Context,
		list domain_list.List,
		ownerID domain_user.UserID,
	) (domain_list.List, error)
	FindOne(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
	) (domain_list.List, error)
	FindAll(
		ctx context.Context,
		userID domain_user.UserID,
	) ([]domain_list.List, error)
	Delete(
		ctx context.Context,
		listID domain_list.ListID,
		userID domain_user.UserID,
	) error
}

func NewListService(lRepo ListRepository) *ListService {
	return &ListService{lRepo: lRepo}
}

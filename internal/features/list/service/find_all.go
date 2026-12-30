package list_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	"github.com/Vidzher/todo-service/internal/pagination"
)

func (s *ListService) FindAll(
	ctx context.Context,
	userID domain_user.UserID,
	limit, offset int,
) (pagination.Page[domain_list.List], error) {
	lists, err := s.lRepo.FindAll(ctx, userID, limit, offset)
	if err != nil {
		return pagination.Page[domain_list.List]{}, err
	}

	paged, err := pagination.NewPage(lists, limit, offset)
	if err != nil {
		return pagination.Page[domain_list.List]{}, err
	}

	return paged, nil
}

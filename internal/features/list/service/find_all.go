package list_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *ListService) FindAll(
	ctx context.Context,
	limit, offset int,
	userID domain_user.UserID,
) ([]domain_list.List, error) {
	lists, err := s.lRepo.FindAll(ctx, userID)
	if err != nil {
		return nil, err
	}

	return lists, nil
}

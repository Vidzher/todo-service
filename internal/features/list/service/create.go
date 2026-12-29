package list_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *ListService) Create(
	ctx context.Context,
	list domain_list.List,
	ownerID domain_user.UserID,
) (domain_list.List, error) {
	list, err := s.lRepo.Create(ctx, list, ownerID)
	if err != nil {
		return domain_list.List{}, err
	}

	return list, nil
}

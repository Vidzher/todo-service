package list_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *ListService) FindOne(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
) (domain_list.List, error) {
	list, err := s.lRepo.FindOne(ctx, listID, userID)
	if err != nil {
		return domain_list.List{}, err
	}

	return list, nil
}

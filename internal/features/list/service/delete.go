package list_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *ListService) Delete(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
) error {
	return s.lRepo.Delete(ctx, listID, userID)
}

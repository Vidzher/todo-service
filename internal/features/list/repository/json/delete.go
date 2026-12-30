package list_repository_json

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (r *ListRepository) Delete(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
) error {
	panic("not implemented")
}

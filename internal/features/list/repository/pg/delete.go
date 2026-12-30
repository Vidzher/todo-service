package list_repository_pg

import (
	"context"
	"fmt"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func (r *ListRepository) Delete(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	query := `
		delete from todo.lists
		where id=$1 and owner_id=$2
	`

	tag, err := r.pool.Exec(ctx, query, listID, userID)
	if err != nil {
		return fmt.Errorf("delete error: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf(
			"delete list with id=%d: %w",
			listID,
			core_errors.ErrNotFound,
		)
	}

	return nil
}

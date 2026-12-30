package list_repository_pg

import (
	"context"
	"errors"
	"fmt"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	list_repository "github.com/Vidzher/todo-service/internal/features/list/repository"
	"github.com/jackc/pgx/v5"
)

func (r *ListRepository) FindOne(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
) (domain_list.List, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	query := `
		select l.id, l.name, l.created_at, l.modified_at, l.owner_id
		from todo.lists l
		join todo.list_members m on l.id=m.list_id
		where m.member_id=$1 and m.list_id=$2
	`

	row := r.pool.QueryRow(ctx, query, userID, listID)

	var listModel list_repository.ListModel
	err := row.Scan(
		&listModel.ID,
		&listModel.Name,
		&listModel.CreatedAt,
		&listModel.ModifiedAt,
		&listModel.OwnerID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain_list.List{}, fmt.Errorf("scan lists: %w", core_errors.ErrNotFound)
		}

		return domain_list.List{}, fmt.Errorf("scan lists: %w", err)
	}

	return domain_list.List{
		ID:         domain_list.ListID(listModel.ID),
		Name:       listModel.Name,
		CreatedAt:  listModel.CreatedAt,
		ModifiedAt: listModel.ModifiedAt,
		OwnerID:    listModel.OwnerID,
	}, nil
}

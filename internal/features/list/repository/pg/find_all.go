package list_repository_pg

import (
	"context"
	"fmt"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	list_repository "github.com/Vidzher/todo-service/internal/features/list/repository"
)

func (r *ListRepository) FindAll(
	ctx context.Context,
	userID domain_user.UserID,
	limit, offset int,
) ([]domain_list.List, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	query := `
		select l.id, l.name, l.created_at, l.modified_at, l.owner_id
		from todo.lists l
		join todo.list_members m on l.id=m.list_id
		where m.member_id=$1
		order by l.created_at desc, l.id desc
		limit $2
		offset $3
	`

	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select lists: %w", err)
	}
	defer rows.Close()

	var listModels []list_repository.ListModel
	for rows.Next() {
		var listModel list_repository.ListModel
		err := rows.Scan(
			&listModel.ID,
			&listModel.Name,
			&listModel.CreatedAt,
			&listModel.ModifiedAt,
			&listModel.OwnerID,
		)
		if err != nil {
			return nil, fmt.Errorf("scan lists: %w", err)
		}

		listModels = append(listModels, listModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("next rows: %w", err)
	}

	lists := list_repository.ToDomains(listModels)

	return lists, nil
}

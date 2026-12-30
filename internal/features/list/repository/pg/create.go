package list_repository_pg

import (
	"context"
	"errors"
	"fmt"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	list_repository "github.com/Vidzher/todo-service/internal/features/list/repository"
	"github.com/jackc/pgx/v5/pgconn"
)

const uniqueViolation = "23505"

func (r *ListRepository) Create(
	ctx context.Context,
	list domain_list.List,
) (domain_list.List, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain_list.List{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	querylist := `
		insert into todo.lists(name, created_at, modified_at, owner_id)
		values($1, $2, $3, $4)
		returning id, name, created_at, modified_at, owner_id
	`

	queryMember := `
		insert into todo.list_members(list_id, member_id)
		values($1, $2)
	`

	row := tx.QueryRow(
		ctx,
		querylist,
		list.Name,
		list.CreatedAt,
		list.ModifiedAt,
		list.OwnerID,
	)

	var listModel list_repository.ListModel
	err = row.Scan(
		&listModel.ID,
		&listModel.Name,
		&listModel.CreatedAt,
		&listModel.ModifiedAt,
		&listModel.OwnerID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return domain_list.List{}, fmt.Errorf(
				"list with name=%s already exists: %w",
				list.Name,
				core_errors.ErrInvalidArgs,
			)
		}

		return domain_list.List{}, fmt.Errorf("create list: %w", err)
	}

	if _, err := tx.Exec(ctx, queryMember, listModel.ID, listModel.OwnerID); err != nil {
		return domain_list.List{}, fmt.Errorf("create list member: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain_list.List{}, fmt.Errorf("tx commit: %w", err)
	}

	return domain_list.List{
		ID:         domain_list.ListID(listModel.ID),
		Name:       listModel.Name,
		CreatedAt:  listModel.CreatedAt,
		ModifiedAt: listModel.ModifiedAt,
		OwnerID:    listModel.OwnerID,
	}, nil
}

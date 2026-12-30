package task_repository_pg

import (
	"context"
	"errors"
	"fmt"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

// Delete implements [task_service.TaskRepository].
func (r *TaskRepository) Delete(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
	taskID int,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	queryMember := `
		select 1
		from todo.list_members
		where list_id=$1 and member_id=$2
	`

	queryTask := `
		delete from todo.tasks
		where id=$1
	`

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var exists int
	err = tx.QueryRow(ctx, queryMember, listID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf(
				"user with id=%d is not a member: %w",
				userID,
				core_errors.ErrForbidden,
			)
		}

		return fmt.Errorf("delete task: %w", err)
	}

	tag, err := tx.Exec(ctx, queryTask, taskID)
	if err != nil {
		return fmt.Errorf("delete rask: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf(
			"delete task with id=%d: %w",
			taskID,
			core_errors.ErrNotFound,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("tx commit: %w", err)
	}

	return nil
}

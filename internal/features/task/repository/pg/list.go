package task_repository_pg

import (
	"context"
	"errors"
	"fmt"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	task_repository "github.com/Vidzher/todo-service/internal/features/task/repository"
	"github.com/jackc/pgx/v5"
)

func (r *TaskRepository) List(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
	limit, offset int,
) ([]domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	queryMember := `
		select 1
		from todo.list_members
		where list_id=$1 and member_id=$2
	`

	queryTask := `
		select id, title, is_completed, created_at, completed_at, deadline, priority_id
		from todo.tasks
		where list_id=$1
		order by created_at desc, id desc
		limit $2
		offset $3
	`

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var exists int
	err = tx.QueryRow(ctx, queryMember, listID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf(
				"user with id=%d is not a member: %w",
				userID,
				core_errors.ErrForbidden,
			)
		}

		return nil, fmt.Errorf("list task: %w", err)
	}

	rows, err := r.pool.Query(ctx, queryTask, listID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select tasks: %w", err)
	}
	defer rows.Close()

	var taskModels []task_repository.TaskModel
	for rows.Next() {
		var taskModel task_repository.TaskModel
		err := rows.Scan(
			&taskModel.ID,
			&taskModel.Title,
			&taskModel.IsCompleted,
			&taskModel.CreatedAt,
			&taskModel.CompletedAt,
			&taskModel.Deadline,
			&taskModel.Priority,
		)
		if err != nil {
			return nil, fmt.Errorf("scan teasks: %w", err)
		}

		taskModels = append(taskModels, taskModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("next rows: %w", err)
	}

	tasks := task_repository.ToDomains(taskModels)

	return tasks, nil
}

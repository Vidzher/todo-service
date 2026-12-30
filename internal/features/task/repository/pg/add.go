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

// TODO: add trigger to update todo.list.modified_at
func (r *TaskRepository) Add(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
	task domain_task.Task,
) (domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	queryMember := `
		select 1
		from todo.list_members
		where list_id=$1 and member_id=$2
	`

	queryTask := `
		insert into todo.tasks(title, is_completed, completed_at, created_at, deadline, priority_id, list_id)
		values ($1, $2, $3, $4, $5, $6, $7)
		returning id, title, is_completed, completed_at, created_at, deadline, priority_id
	`

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain_task.Task{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var exists int
	err = tx.QueryRow(ctx, queryMember, listID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain_task.Task{}, fmt.Errorf(
				"user with id=%d is not a member: %w",
				userID,
				core_errors.ErrForbidden,
			)
		}

		return domain_task.Task{}, fmt.Errorf("create task: %w", err)
	}

	row := tx.QueryRow(
		ctx,
		queryTask,
		task.Title,
		task.IsCompleted,
		task.CompletedAt,
		task.CreatedAt,
		task.Deadline.Value(),
		task.Priority.Value(),
		listID,
	)

	var taskModel task_repository.TaskModel
	err = row.Scan(
		&taskModel.ID,
		&taskModel.Title,
		&taskModel.IsCompleted,
		&taskModel.CompletedAt,
		&taskModel.CreatedAt,
		&taskModel.Deadline,
		&taskModel.Priority,
	)
	if err != nil {
		return domain_task.Task{}, fmt.Errorf("create task: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain_task.Task{}, fmt.Errorf("tx commit: %w", err)
	}

	return domain_task.Task{
		ID:          taskModel.ID,
		Title:       taskModel.Title,
		IsCompleted: taskModel.IsCompleted,
		CreatedAt:   taskModel.CreatedAt,
		CompletedAt: taskModel.CompletedAt,
		Deadline:    domain_task.NewDeadline(taskModel.Deadline),
		Priority:    domain_task.NewPriority(taskModel.Priority),
	}, nil
}

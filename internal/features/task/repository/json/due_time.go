package task_repository_json

import (
	"context"
	"errors"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func (r *TaskRepository) DueTime(ctx context.Context, userID domain_user.UserID, from time.Time, to time.Time) ([]domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	tasks, err := r.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	var filteredTasks []domain_task.Task
	for _, task := range tasks {
		if ctx.Err() != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return nil, core_errors.ErrTimeout
			}

			return nil, ctx.Err()
		}

		if task.IsCompleted {
			continue
		}

		if task.Deadline.Value().After(from) &&
			task.Deadline.Value().Before(to) {
			filteredTasks = append(filteredTasks, task)
		}
	}

	return filteredTasks, nil
}

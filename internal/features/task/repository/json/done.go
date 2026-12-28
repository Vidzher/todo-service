package task_repository_json

import (
	"context"
	"fmt"
	"time"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	task_repository "github.com/Vidzher/todo-service/internal/features/task/repository"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *TaskRepository) Done(ctx context.Context, userID domain_user.UserID, taskID int) error {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	tasks, err := r.List(ctx, userID)
	if err != nil {
		return err
	}

	taskModels := make([]task_repository.TaskModel, len(tasks))
	for i, t := range tasks {
		taskModels[i] = task_repository.ToModel(t)
	}

	found := false
	for i, task := range tasks {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if task.ID == taskID {
			now := time.Now()
			tasks[i].IsCompleted = true
			tasks[i].CompletedAt = &now

			taskModels[i].IsCompleted = true
			taskModels[i].CompletedAt = &now

			found = true

			break
		}
	}

	if !found {
		return fmt.Errorf("%w: %d", core_errors.ErrNotFound, taskID)
	}

	if err := utils.WriteToJSON(taskModels, r.filePath); err != nil {
		return fmt.Errorf("failed to write to JSON: %w", err)
	}

	r.cache.Delete(userID)

	return nil
}

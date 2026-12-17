package task_repository_json

import (
	"context"
	"fmt"
	"time"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *TaskRepository) Done(ctx context.Context, taskID int) error {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	tasks, err := r.List(ctx)
	if err != nil {
		return err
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
			found = true

			break
		}
	}

	if !found {
		return fmt.Errorf("%w: %d", core_errors.ErrNotFound, taskID)
	}

	if err := utils.WriteToJSON(tasks, r.filePath); err != nil {
		return fmt.Errorf("failed to write to JSON: %w", err)
	}

	return nil
}

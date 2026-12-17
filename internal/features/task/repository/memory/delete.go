package task_repository_memory

import (
	"context"
	"fmt"
	"slices"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func (r *TaskRepository) Delete(ctx context.Context, taskID int) error {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	found := false
	for i, task := range r.storage {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if task.ID == taskID {
			r.storage = slices.Delete(r.storage, i, i+1)
			found = true

			break
		}
	}

	if !found {
		return fmt.Errorf("%w: %d", core_errors.ErrNotFound, taskID)
	}

	return nil
}

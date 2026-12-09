package cli_json_repository

import (
	"fmt"
	"time"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func (r *TaskJSONRepository) Done(taskID int) error {
	tasks, err := r.List()
	if err != nil {
		return err
	}

	found := false
	for i, task := range tasks {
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

	if err := r.writeToJSON(tasks); err != nil {
		return fmt.Errorf("failed to write to JSON: %w", err)
	}

	return nil
}

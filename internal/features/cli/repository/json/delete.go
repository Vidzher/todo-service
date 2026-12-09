package cli_repository_json

import (
	"fmt"
	"slices"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func (r *TaskJSONRepository) Delete(taskID int) error {
	tasks, err := r.List()
	if err != nil {
		return err
	}

	found := false
	for i, task := range tasks {
		if task.ID == taskID {
			tasks = slices.Delete(tasks, i, i+1)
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

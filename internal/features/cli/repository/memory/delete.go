package cli_repository_memory

import (
	"fmt"
	"slices"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func (r *TasksMemoryRepository) Delete(taskID int) error {
	found := false
	for i, task := range r.storage {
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

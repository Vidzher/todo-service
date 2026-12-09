package cli_repository_memory

import (
	"fmt"
	"time"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func (r *TasksMemoryRepository) Done(taskID int) error {
	found := false
	for i, task := range r.storage {
		if task.ID == taskID {
			now := time.Now()
			r.storage[i].IsCompleted = true
			r.storage[i].CompletedAt = &now
			found = true

			break
		}
	}

	if !found {
		return fmt.Errorf("%w: %d", core_errors.ErrNotFound, taskID)
	}

	return nil
}

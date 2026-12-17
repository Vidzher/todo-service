package task_repository_memory

import (
	"context"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

func (r *TaskRepository) Add(ctx context.Context, task domain_task.Task) (domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	if len(r.storage) == 0 {
		task.ID = 1
	} else {
		task.ID = r.storage[len(r.storage)-1].ID + 1
	}

	if ctx.Err() != nil {
		return domain_task.Task{}, ctx.Err()
	}

	r.storage = append(r.storage, task)
	return task, nil
}

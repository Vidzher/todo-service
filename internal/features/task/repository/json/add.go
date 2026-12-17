package task_repository_json

import (
	"context"
	"errors"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *TaskRepository) Add(ctx context.Context, task domain_task.Task) (domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	var tasks []domain_task.Task

	tasks, err := r.List(ctx)
	if err != nil {
		return domain_task.Task{}, err
	}

	if len(tasks) == 0 {
		task.ID = 1
	} else {
		task.ID = tasks[len(tasks)-1].ID + 1
	}
	tasks = append(tasks, task)

	if ctx.Err() != nil {
		return domain_task.Task{}, ctx.Err()
	}

	if err := utils.WriteToJSON(tasks, r.filePath); err != nil {
		return domain_task.Task{}, errors.New("failed to write to JSON")
	}

	return task, nil
}

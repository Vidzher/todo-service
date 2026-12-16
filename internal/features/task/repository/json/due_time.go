package task_repository_json

import (
	"context"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

func (r *TaskRepository) DueTime(ctx context.Context, from time.Time, to time.Time) ([]domain_task.Task, error) {
	tasks, err := r.List()
	if err != nil {
		return nil, err
	}

	var filteredTasks []domain_task.Task
	for _, task := range tasks {
		if task.IsCompleted {
			continue
		}

		if task.Deadline.After(from) && task.Deadline.Before(to) {
			filteredTasks = append(filteredTasks, task)
		}
	}

	return filteredTasks, nil
}

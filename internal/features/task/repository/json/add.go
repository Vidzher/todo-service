package task_repository_json

import (
	"context"
	"errors"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	task_repository "github.com/Vidzher/todo-service/internal/features/task/repository"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *TaskRepository) Add(ctx context.Context, userID domain_user.UserID, task domain_task.Task) (domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	tasks, err := r.List(ctx, userID)
	if err != nil {
		return domain_task.Task{}, err
	}

	taskModels := make([]task_repository.TaskModel, len(tasks))
	for i, t := range tasks {
		taskModels[i] = task_repository.ToModel(t)
	}

	if len(tasks) == 0 {
		task.ID = 1
	} else {
		task.ID = tasks[len(tasks)-1].ID + 1
	}

	taskModels = append(taskModels, task_repository.ToModel(task))

	if ctx.Err() != nil {
		return domain_task.Task{}, ctx.Err()
	}

	if err := utils.WriteToJSON(taskModels, r.filePath); err != nil {
		return domain_task.Task{}, errors.New("failed to write to JSON")
	}

	r.cache.Delete(userID)

	return task, nil
}

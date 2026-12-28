package task_repository_json

import (
	"context"
	"errors"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	task_repository "github.com/Vidzher/todo-service/internal/features/task/repository"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *TaskRepository) Import(
	ctx context.Context,
	userID domain_user.UserID,
	tasks []domain_task.Task,
) ([]domain_task.Task, error) {
	taskList, err := r.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	for _, t := range tasks {
		t.ID = taskList[len(taskList)-1].ID + 1
		taskList = append(taskList, t)
	}

	taskModels := make([]task_repository.TaskModel, len(taskList))
	for i, t := range taskList {
		taskModels[i] = task_repository.ToModel(t)
	}

	if err := utils.WriteToJSON(taskModels, r.filePath); err != nil {
		return nil, errors.New("failed to write to JSON")
	}

	var result []domain_task.Task
	for _, t := range taskModels {
		result = append(result, task_repository.ToDomain(t))
	}

	r.cache.Delete(userID)

	return result, nil
}

package task_repository_json

import (
	"context"
	"encoding/json"
	"errors"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	task_repository "github.com/Vidzher/todo-service/internal/features/task/repository"
	"github.com/Vidzher/todo-service/internal/utils"
)

// TODO: fix ID collissions
func (r *TaskRepository) Import(ctx context.Context, data [][]byte) ([]domain_task.Task, error) {
	tasks, err := r.List(ctx)
	if err != nil {
		return nil, err
	}

	taskModels := make([]task_repository.TaskModel, len(tasks))
	for i, t := range tasks {
		taskModels[i] = task_repository.ToModel(t)
	}

	for _, d := range data {
		var tmp []task_repository.TaskModel
		if err := json.Unmarshal(d, &tmp); err != nil {
			return nil, err
		}

		taskModels = append(taskModels, tmp...)
	}

	if err := utils.WriteToJSON(taskModels, r.filePath); err != nil {
		return nil, errors.New("failed to write to JSON")
	}

	var result []domain_task.Task
	for _, t := range taskModels {
		result = append(result, task_repository.ToDomain(t))
	}

	return tasks, nil
}

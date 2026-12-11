package task_repository_json

import (
	"errors"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *TaskRepository) Add(task domain_task.Task) (domain_task.Task, error) {
	var tasks []domain_task.Task

	tasks, err := r.List()
	if err != nil {
		return domain_task.Task{}, err
	}

	if len(tasks) == 0 {
		task.ID = 1
	} else {
		task.ID = tasks[len(tasks)-1].ID + 1
	}
	tasks = append(tasks, task)

	if err := utils.WriteToJSON(tasks, r.filePath); err != nil {
		return domain_task.Task{}, errors.New("failed to write to JSON")
	}

	return task, nil
}

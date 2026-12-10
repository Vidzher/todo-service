package task_repository_json

import (
	"encoding/json"
	"os"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskRepository struct {
	filePath string
}

func NewTaskRepository(path string) *TaskRepository {
	return &TaskRepository{filePath: path}
}

func (r *TaskRepository) writeToJSON(tasks []domain_task.Task) error {
	d, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(r.filePath, d, 0755); err != nil {
		return err
	}

	return nil
}

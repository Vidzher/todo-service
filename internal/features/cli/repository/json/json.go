package cli_repository_json

import (
	"encoding/json"
	"os"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskJSONRepository struct {
	filePath string
}

func NewJSONRepository(path string) *TaskJSONRepository {
	return &TaskJSONRepository{filePath: path}
}

func (r *TaskJSONRepository) writeToJSON(tasks []domain_task.Task) error {
	d, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(r.filePath, d, 0755); err != nil {
		return err
	}

	return nil
}

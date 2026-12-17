package task_repository_json

import "time"

type TaskRepository struct {
	filePath  string
	opTimeout time.Duration
}

func NewTaskRepository(path string, timeout time.Duration) *TaskRepository {
	return &TaskRepository{filePath: path, opTimeout: timeout}
}

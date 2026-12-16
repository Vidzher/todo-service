package task_repository_json

type TaskRepository struct {
	filePath string
}

func NewTaskRepository(path string) *TaskRepository {
	return &TaskRepository{filePath: path}
}

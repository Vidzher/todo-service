package cli_repository_memory

import domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"

type TasksMemoryRepository struct {
	storage []domain_task.Task
}

func NewMemoryRepository() *TasksMemoryRepository {
	return &TasksMemoryRepository{
		storage: make([]domain_task.Task, 0),
	}
}

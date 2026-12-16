package task_repository_memory

import domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"

type TaskRepository struct {
	storage []domain_task.Task
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		storage: make([]domain_task.Task, 0),
	}
}

package task_repository_memory

import (
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskRepository struct {
	storage   []domain_task.Task
	opTimeout time.Duration
}

func NewTaskRepository(timeout time.Duration) *TaskRepository {
	return &TaskRepository{
		storage:   make([]domain_task.Task, 0),
		opTimeout: timeout,
	}
}

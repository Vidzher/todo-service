package task_repository_pg

import (
	core_pg "github.com/Vidzher/todo-service/internal/core/pg"
)

type TaskRepository struct {
	pool *core_pg.Pool
}

func NewTaskRepository(pool *core_pg.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

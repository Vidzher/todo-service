package task_repository_json

import (
	"time"

	"github.com/Vidzher/todo-service/internal/cache"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskRepository struct {
	filePath  string
	opTimeout time.Duration
	cache     *cache.Cache[int, []domain_task.Task]
}

func NewTaskRepository(path string, timeout, cacheTTL time.Duration) *TaskRepository {
	return &TaskRepository{
		filePath:  path,
		opTimeout: timeout,
		cache:     cache.NewCache[int, []domain_task.Task](cacheTTL, nil),
	}
}

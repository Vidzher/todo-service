package cli_repository_memory

import (
	"fmt"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *TasksMemoryRepository) List(opts ...domain_task.ListOptions) ([]domain_task.Task, error) {
	cfg := &domain_task.ListConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	var tmp []domain_task.Task = r.storage

	if cfg.Col != "" && cfg.Sortdir != "" {
		tasks, err := utils.SortTasks(tmp, cfg.Col, cfg.Sortdir)
		tmp = tasks
		if err != nil {
			return nil, fmt.Errorf("%w: %s", core_errors.ErrInvalidArgs, err)
		}
	}

	if cfg.Col != "" && cfg.Cond != "" {
		tasks, err := utils.FilterTasks(tmp, cfg.Col, cfg.Cond)
		tmp = tasks
		if err != nil {
			return nil, fmt.Errorf("%w: %s", core_errors.ErrInvalidArgs, err)
		}
	}

	copy := make([]domain_task.Task, len(tmp))
	for i, task := range tmp {
		copy[i] = task.Clone()
	}

	return copy, nil
}

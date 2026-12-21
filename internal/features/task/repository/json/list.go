package task_repository_json

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	task_repository "github.com/Vidzher/todo-service/internal/features/task/repository"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *TaskRepository) List(ctx context.Context, opts ...domain_task.ListOptions) ([]domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	cfg := &domain_task.ListConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	var tasksModels []task_repository.TaskModel

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("cannot read file: %s", r.filePath)
		}

	} else if len(data) > 0 {
		if err := json.Unmarshal(data, &tasksModels); err != nil {
			return nil, fmt.Errorf("unmarshall %s: %w", r.filePath, err)
		}
	}

	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, core_errors.ErrTimeout
		}
	}

	tasks := make([]domain_task.Task, len(tasksModels))
	for i, t := range tasksModels {
		tasks[i] = task_repository.ToDomain(t)
	}

	if cfg.Col != "" && cfg.Cond != "" {
		tasks, err = utils.FilterTasks(tasks, cfg.Col, cfg.Cond)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", core_errors.ErrInvalidArgs, err)
		}
	}

	if cfg.Col != "" && cfg.Sortdir != "" {
		tasks, err = utils.SortTasks(tasks, cfg.Col, cfg.Sortdir)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", core_errors.ErrInvalidArgs, err)
		}
	}

	return tasks, nil
}

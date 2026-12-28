package task_repository_json

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	task_repository "github.com/Vidzher/todo-service/internal/features/task/repository"
	"github.com/Vidzher/todo-service/internal/utils"
)

/*
CUM BEFORE                  CUM AFTER
BLANK LIST: 3568KB			1024KB
SORT LIST: 5124KB			1024KB
FILTER LIST: 7686KB			512KB
*/
func (r *TaskRepository) List(
	ctx context.Context,
	userID domain_user.UserID,
	opts ...domain_task.ListOptions,
) ([]domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	cfg := &domain_task.ListConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	var tasks []domain_task.Task

	cached, ok := r.cache.Get(userID)
	if ok {
		tasks = cloneTasks(cached)
	} else {
		data, err := os.ReadFile(r.filePath)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("cannot read file: %s", r.filePath)
			}

		} else if len(data) > 0 {
			var tasksModels []task_repository.TaskModel
			if err := json.Unmarshal(data, &tasksModels); err != nil {
				return nil, fmt.Errorf("unmarshall %s: %w", r.filePath, err)
			}

			tasks = make([]domain_task.Task, len(tasksModels))
			for i, t := range tasksModels {
				tasks[i] = task_repository.ToDomain(t)
			}

			r.cache.Set(userID, tasks)
			tasks = cloneTasks(tasks)
		}
	}

	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, core_errors.ErrTimeout
		}
	}

	if cfg.Col != "" && cfg.Cond != "" {
		var err error
		tasks, err = utils.FilterTasks(tasks, cfg.Col, cfg.Cond)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", core_errors.ErrInvalidArgs, err)
		}
	}

	if cfg.Col != "" && cfg.Sortdir != "" {
		var err error
		tasks, err = utils.SortTasks(tasks, cfg.Col, cfg.Sortdir)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", core_errors.ErrInvalidArgs, err)
		}
	}

	return tasks, nil
}

func cloneTasks(tasks []domain_task.Task) []domain_task.Task {
	copy := make([]domain_task.Task, len(tasks))
	for i := range tasks {
		copy[i] = tasks[i].Clone()
	}

	return copy
}

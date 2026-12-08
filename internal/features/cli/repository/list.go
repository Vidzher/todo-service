package cli_json_repository

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

// TODO: return deep copy of slice to prevent mutations
func (r *TaskJSONRepository) List(opts ...domain_task.ListOptions) ([]domain_task.Task, error) {
	cfg := &domain_task.ListConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	var tasks []domain_task.Task

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("cannot read file: %s", r.filePath)
		}

	} else if len(data) > 0 {
		if err := json.Unmarshal(data, &tasks); err != nil {
			return nil, fmt.Errorf("unmarshall %s: %w", r.filePath, err)
		}
	}

	if cfg.Col != "" && cfg.Sortdir != "" {
		tasks, err = sortTasks(tasks, cfg.Col, cfg.Sortdir)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", core_errors.ErrInvalidArgs, err)
		}
	}

	if cfg.Col != "" && cfg.Cond != "" {
		tasks, err = filterTasks(tasks, cfg.Col, cfg.Cond)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", core_errors.ErrInvalidArgs, err)
		}
	}

	return tasks, nil
}

func sortTasks(
	tasks []domain_task.Task,
	col string,
	order string,
) ([]domain_task.Task, error) {
	comparators := map[string]func(a, b domain_task.Task) int{
		"completed": func(a, b domain_task.Task) int {
			if a.IsCompleted == b.IsCompleted {
				return 0
			}
			if !a.IsCompleted && b.IsCompleted {
				return -1
			}

			return 1
		},

		"priority": func(a, b domain_task.Task) int {
			return cmp.Compare(a.Priority, b.Priority)
		},

		"deadline": func(a, b domain_task.Task) int {
			return a.Deadline.Compare(b.Deadline)
		},
	}

	compFn, ok := comparators[strings.ToLower(col)]
	if !ok {
		return nil, fmt.Errorf("unknown sort filed %s", col)
	}

	slices.SortFunc(tasks, func(a, b domain_task.Task) int {
		res := compFn(a, b)
		if strings.ToLower(order) == "desc" {
			return -res
		}

		return res
	})

	return tasks, nil
}

func filterTasks(
	tasks []domain_task.Task,
	col string,
	condition string,
) ([]domain_task.Task, error) {
	predicates := map[string]func(t domain_task.Task, val string) (bool, error){
		"completed": func(t domain_task.Task, val string) (bool, error) {
			parsedBool, err := strconv.ParseBool(val)
			if err != nil {
				return false, err
			}

			return t.IsCompleted == parsedBool, nil
		},

		"priority": func(t domain_task.Task, val string) (bool, error) {
			rawPriority, err := strconv.Atoi(val)
			if err != nil {
				return false, err
			}

			targetPriority := domain_task.Priority(rawPriority)
			if targetPriority.IsValid() {
				return t.Priority == targetPriority, nil
			}

			return false, fmt.Errorf("unknown value in property `priority`: %d", targetPriority)
		},

		"deadline": func(t domain_task.Task, val string) (bool, error) {
			targetDeadline, err := time.Parse("02-01-2006", val)
			if err != nil {
				return false, err
			}

			return t.Deadline.Equal(targetDeadline), nil
		},
	}

	predFn, ok := predicates[strings.ToLower(col)]
	if !ok {
		return nil, fmt.Errorf("unknown sort filed %s", col)
	}

	var filtered []domain_task.Task
	for _, task := range tasks {
		match, err := predFn(task, condition)
		if err != nil {
			return nil, err
		}

		if match {
			filtered = append(filtered, task)
		}
	}

	return filtered, nil
}

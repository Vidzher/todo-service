package cli_json_repository

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

func (r *TaskJSONRepository) List(col, sortdir, condition *string) ([]domain_task.Task, error) {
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

	if col != nil && sortdir != nil {
		sortTasks(tasks, *col, *sortdir)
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

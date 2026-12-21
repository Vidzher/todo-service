package utils

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

func SortTasks(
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
			return cmp.Compare(a.Priority.Value(), b.Priority.Value())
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

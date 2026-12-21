package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

func FilterTasks(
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

			targetPriority := domain_task.NewPriority(
				domain_task.PriorityEnum(rawPriority),
			)
			if targetPriority.IsValid() {
				return t.Priority.Value() == targetPriority.Value(), nil
			}

			return false, fmt.Errorf("unknown value in property `priority`: %d", targetPriority)
		},

		"deadline": func(t domain_task.Task, val string) (bool, error) {
			rawDeadline, err := time.Parse("02-01-2006", val)
			if err != nil {
				return false, err
			}
			targetDeadline := domain_task.NewDeadline(rawDeadline)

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

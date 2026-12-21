package task_handler_cobra

import (
	"context"
	"fmt"
	"strings"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/spf13/cobra"
)

func (h *TaskHandler) Add(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	title := strings.Join(args, " ")
	rawPriority, err := cmd.Flags().GetString("priority")
	if err != nil {
		return err
	}

	deadline, err := cmd.Flags().GetString("deadline")
	if err != nil {
		return err
	}

	priority, err := parsePriority(rawPriority)
	if err != nil {
		return err
	}

	d, err := validateDeadline(deadline)
	if err != nil {
		return fmt.Errorf("add task: %w", err)
	}

	task := domain_task.NewTask(title, d, priority)
	_, err = h.tService.Add(ctx, task)
	if err != nil {
		return fmt.Errorf("add task: %w", err)
	}

	return nil
}

func validateDeadline(deadline string) (time.Time, error) {
	if len(deadline) == 0 {
		return time.Time{}, fmt.Errorf("%w: task must have a deadline", core_errors.ErrInvalidArgs)
	}

	dParsed, err := time.Parse("02-01-2006", deadline)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: invalid date format", core_errors.ErrInvalidArgs)
	}

	if dParsed.Before(time.Now()) {
		return time.Time{}, fmt.Errorf("%w: deadline %v is exceeded", core_errors.ErrInvalidArgs, deadline)
	}

	return dParsed, nil
}

func parsePriority(rawPriority string) (domain_task.PriorityEnum, error) {
	switch rawPriority {
	case "low":
		return domain_task.Low, nil

	case "medium":
		return domain_task.Medium, nil

	case "high":
		return domain_task.High, nil

	default:
		return domain_task.Unspecified, fmt.Errorf("unspecified priority: %s", rawPriority)
	}
}

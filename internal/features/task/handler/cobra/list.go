package task_handler_cobra

import (
	"context"
	"errors"
	"fmt"
	"strings"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/spf13/cobra"
)

func (h *TaskHandler) List(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	flags, err := parseListFlags(cmd)
	if err != nil {
		return fmt.Errorf("task list: %w", err)
	}

	if err := validateFlags(
		flags.Column,
		flags.Sortdir,
	); err != nil {
		return fmt.Errorf("task list: %w", err)
	}

	tasks, err := h.tService.List(
		ctx,
		flags.Column,
		flags.Sortdir,
		flags.Condition,
	)
	if err != nil {
		return fmt.Errorf("list tasks: %w", err)
	}

	printList(tasks)

	return nil
}

func printList(tasks []domain_task.Task) {
	fmt.Printf(
		"%-4s %-10s %-30s %-10s %-10s %s\n",
		"ID",
		"COMPLETED",
		"TITLE",
		"PRIORITY",
		"CREATED",
		"DEADLINE",
	)
	fmt.Println(strings.Repeat("-", 90))

	for _, task := range tasks {
		fmt.Printf(
			"%-4d %-10t %-30s %-10d %-10s %s\n",
			task.ID,
			task.IsCompleted,
			truncate(task.Title, 30),
			task.Priority,
			task.CreatedAt.Format("02-01-2006"),
			task.Deadline.Value().Format("02-01-2006"),
		)
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func parseListFlags(cmd *cobra.Command) (struct {
	Column    string
	Sortdir   string
	Condition string
}, error) {
	col, err := cmd.Flags().GetString("col")
	if err != nil {
		return struct {
			Column    string
			Sortdir   string
			Condition string
		}{}, fmt.Errorf("cannot parse flag `col`: %w", err)
	}
	sortdir, err := cmd.Flags().GetString("sortdir")
	if err != nil {
		return struct {
			Column    string
			Sortdir   string
			Condition string
		}{}, fmt.Errorf("cannot parse flag `sortdir`: %w", err)
	}
	cond, err := cmd.Flags().GetString("cond")
	if err != nil {
		return struct {
			Column    string
			Sortdir   string
			Condition string
		}{}, fmt.Errorf("cannot parse flag `cond`: %w", err)
	}

	return struct {
		Column    string
		Sortdir   string
		Condition string
	}{
		Column:    col,
		Sortdir:   sortdir,
		Condition: cond,
	}, nil
}

func validateFlags(column, sortdir string) error {
	var errs []error

	if column != "" {
		switch strings.ToLower(column) {
		case "completed", "priority", "deadline":
			break

		default:
			errs = append(errs, fmt.Errorf(
				"%w: `column`=%s",
				core_errors.ErrInvalidArgs,
				column,
			))
		}
	}

	if sortdir != "" {
		switch strings.ToLower(sortdir) {
		case "asc", "desc":
			break

		default:
			errs = append(errs, fmt.Errorf(
				"%w: `sortdir`=%s",
				core_errors.ErrInvalidArgs,
				sortdir,
			))
		}
	}

	return errors.Join(errs...)
}

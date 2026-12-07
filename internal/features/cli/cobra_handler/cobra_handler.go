package cobra_handler

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/spf13/cobra"
)

type CobraHandler struct {
	manager TaskManager
}

type TaskManager interface {
	Add(
		title string,
		priority domain_task.Priority,
		deadline time.Time,
	) error
	List() ([]domain_task.Task, error)
	Done(taskID int) error
	Delete(taskID int) error
}

func NewCobraHandler(manager TaskManager) *CobraHandler {
	return &CobraHandler{manager: manager}
}

func (h *CobraHandler) Add(cmd *cobra.Command, args []string) error {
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

	h.manager.Add(title, priority, d)
	return nil
}

func (h *CobraHandler) List(cmd *cobra.Command, args []string) error {
	tasks, err := h.manager.List()
	if err != nil {
		return fmt.Errorf("list tasks: %w", err)
	}

	fmt.Printf("%-4s %-10s %-30s %-10s %-10s %s\n", "ID", "COMPLETED", "TITLE", "PRIORITY", "CREATED", "DEADLINE")
	fmt.Println(strings.Repeat("-", 90))

	for _, task := range tasks {
		fmt.Printf(
			"%-4d %-10t %-30s %-10d %-10s %s\n",
			task.ID,
			task.IsCompleted,
			truncate(task.Title, 30),
			task.Priority,
			task.CreatedAt.Format("02-01-2006"),
			task.Deadline.Format("02-01-2006"),
		)
	}

	return nil
}

func (h *CobraHandler) Done(cmd *cobra.Command, args []string) error {
	taskID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("done task: %w", err)
	}
	return h.manager.Done(taskID)
}

func (h *CobraHandler) Delete(cmd *cobra.Command, args []string) error {
	taskID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return h.manager.Delete(taskID)
}

func validateDeadline(deadline string) (time.Time, error) {
	if len(deadline) == 0 {
		return time.Time{}, fmt.Errorf("%w: task must have a title", core_errors.ErrInvalidArgs)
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

func parsePriority(rawPriority string) (domain_task.Priority, error) {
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

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

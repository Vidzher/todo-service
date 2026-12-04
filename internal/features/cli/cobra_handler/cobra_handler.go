package cobra_handler

import (
	"errors"
	"strings"

	"github.com/Vidzher/todo-service/internal/features/cli/task_manager"
	"github.com/spf13/cobra"
)

type CobraHandler struct {
	manager *task_manager.TaskManager
}

func NewCobraHandler(manager *task_manager.TaskManager) *CobraHandler {
	return &CobraHandler{manager: manager}
}

func (h *CobraHandler) Add(cmd *cobra.Command, args []string) error {
	title := strings.Join(args, " ")
	priority, err := cmd.Flags().GetString("priority")
	if err != nil {
		return err
	}

	deadline, err := cmd.Flags().GetString("deadline")
	if err != nil {
		return err
	}

	if err := h.validateDeadline(deadline); err != nil {
		return err
	}

	h.manager.Add(title, priority, deadline)
	return nil
}

func (h *CobraHandler) List(cmd *cobra.Command, args []string) error {
	h.manager.List()
	return nil
}

func (h *CobraHandler) Done(cmd *cobra.Command, args []string) error {
	h.manager.Done()
	return nil
}

func (h *CobraHandler) Delete(cmd *cobra.Command, args []string) error {
	h.manager.Delete()
	return nil
}

// Deadline format DD-MM-YYYY
func (h *CobraHandler) validateDeadline(deadline string) error {
	if len(deadline) == 0 {
		return errors.New("New task must have deadline")
	}

	return nil
}

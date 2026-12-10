package task_handler_cobra

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (h *TaskHandler) Delete(cmd *cobra.Command, args []string) error {
	taskID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return h.tService.Delete(taskID)
}

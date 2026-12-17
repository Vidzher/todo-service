package task_handler_cobra

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (h *TaskHandler) Delete(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	taskID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return h.tService.Delete(ctx, taskID)
}

package cobra_handler

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (h *CobraHandler) Done(cmd *cobra.Command, args []string) error {
	taskID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("done task: %w", err)
	}
	return h.manager.Done(taskID)
}

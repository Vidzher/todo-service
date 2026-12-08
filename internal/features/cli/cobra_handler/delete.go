package cobra_handler

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (h *CobraHandler) Delete(cmd *cobra.Command, args []string) error {
	taskID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return h.manager.Delete(taskID)
}

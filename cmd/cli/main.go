package main

import (
	"fmt"
	"os"

	task_handler_cobra "github.com/Vidzher/todo-service/internal/features/task/handler/cobra"
	task_repository_json "github.com/Vidzher/todo-service/internal/features/task/repository/json"
	task_repository_memory "github.com/Vidzher/todo-service/internal/features/task/repository/memory"
	task_service "github.com/Vidzher/todo-service/internal/features/task/service"
	"github.com/spf13/cobra"
)

var (
	priority  string
	deadline  string
	col       string
	direction string
	condition string
)

func main() {
	// cannot be correctly implemented in this CLI
	memoryStorage := task_repository_memory.NewTaskRepository()
	_ = memoryStorage

	JSONStorage := task_repository_json.NewTaskRepository("tasks.json")
	service := task_service.NewTaskService(JSONStorage)
	handler := task_handler_cobra.NewTaskHandler(service)

	rootCmd := &cobra.Command{
		Use:   "todo-cli",
		Short: "Personal task-manager",
	}

	addCmd := &cobra.Command{
		Use:   "add [title]",
		Short: "Add a new task",
		Args:  cobra.MinimumNArgs(1),
		RunE:  handler.Add,
	}
	addCmd.Flags().StringVarP(
		&priority,
		"priority",
		"p",
		"medium", "task priority (high, medium, low)",
	)
	addCmd.Flags().StringVarP(
		&deadline,
		"deadline",
		"d",
		"", "task deadline (MM-DD-YYYY)",
	)

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "All tasks list",
		RunE:  handler.List,
	}
	listCmd.Flags().StringVar(
		&col,
		"col",
		"",
		"accepts one of the table column to sort/filter by (completed, priority, deadline)",
	)
	listCmd.Flags().StringVar(
		&direction,
		"sortdir",
		"asc",
		"accepts sort direction(asc, desc)",
	)
	listCmd.Flags().StringVar(
		&condition,
		"cond",
		"",
		"accepts condition for filtering",
	)

	doneCmd := &cobra.Command{
		Use:   "done [task id]",
		Short: "Mark task as completed",
		Args:  cobra.MinimumNArgs(1),
		RunE:  handler.Done,
	}

	deleteCmd := &cobra.Command{
		Use:   "delete [task id]",
		Short: "Delete task by it's id",
		Args:  cobra.MinimumNArgs(1),
		RunE:  handler.Delete,
	}

	rootCmd.AddCommand(addCmd, listCmd, doneCmd, deleteCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

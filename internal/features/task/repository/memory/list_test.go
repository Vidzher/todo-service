package task_repository_memory

import (
	"context"
	"testing"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	"github.com/stretchr/testify/require"
)

func TestInMemoryList(t *testing.T) {
	createdAt := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	deadline := domain_task.NewDeadline(
		time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC),
	)
	timeout := 5 * time.Second

	cases := []struct {
		name     string
		input    domain_task.Task
		mutation func(tasks []domain_task.Task) []domain_task.Task
	}{
		{
			name: "VALID: Change task title on copied storage",
			input: domain_task.Task{
				ID:          0,
				Title:       "Title",
				IsCompleted: false,
				CreatedAt:   createdAt,
				CompletedAt: nil,
				Deadline:    deadline,
				Priority:    domain_task.NewPriority(domain_task.Medium),
			},
			mutation: func(tasks []domain_task.Task) []domain_task.Task {
				tasks[0].Title = "New title"
				return tasks
			},
		},
		{
			name: "VALID: Change task completion time on copied storage",
			input: domain_task.Task{
				ID:          0,
				Title:       "Title",
				IsCompleted: false,
				CreatedAt:   createdAt,
				CompletedAt: nil,
				Deadline:    deadline,
				Priority:    domain_task.NewPriority(domain_task.Medium),
			},
			mutation: func(tasks []domain_task.Task) []domain_task.Task {
				now := time.Now()
				tasks[0].CompletedAt = &now
				return tasks
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := NewTaskRepository(timeout)
			ctx := context.Background()

			task, err := repo.Add(ctx, c.input)
			require.NoError(t, err)

			copy, err := repo.List(ctx)
			require.NoError(t, err)
			require.Len(t, copy, 1)

			c.mutation(copy)

			copyAgain, err := repo.List(ctx)
			require.NoError(t, err)

			require.NotEqual(t, task, copy[0])
			require.Equal(t, task, copyAgain[0])
		})
	}
}

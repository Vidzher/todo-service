package cli_repository_memory

import (
	"testing"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	"github.com/stretchr/testify/require"
)

func TestInMemoryList(t *testing.T) {
	createdAt := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	deadline := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)

	cases := []struct {
		name     string
		input    domain_task.Task
		expected domain_task.Task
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
				Priority:    domain_task.Medium,
			},
			expected: domain_task.Task{
				ID:          1,
				Title:       "Title",
				IsCompleted: false,
				CreatedAt:   createdAt,
				CompletedAt: nil,
				Deadline:    deadline,
				Priority:    domain_task.Medium,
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
				Priority:    domain_task.Medium,
			},
			expected: domain_task.Task{
				ID:          1,
				Title:       "Title",
				IsCompleted: false,
				CreatedAt:   createdAt,
				CompletedAt: nil,
				Deadline:    deadline,
				Priority:    domain_task.Medium,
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
			repo := NewMemoryRepository()

			require.NoError(t, repo.Add(c.input))

			copy, err := repo.List()
			require.NoError(t, err)
			require.Len(t, copy, 1)

			c.mutation(copy)

			copyAgain, err := repo.List()
			require.NoError(t, err)

			require.NotEqual(t, c.expected, copy[0])
			require.Equal(t, c.expected, copyAgain[0])
		})
	}
}

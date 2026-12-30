package task_service

import (
	"context"
	"testing"
	"time"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	task_importer "github.com/Vidzher/todo-service/internal/features/task/importer"
	mock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestImportTasks(t *testing.T) {
	limit := 5
	timeout := 2 * time.Second
	createdAt := time.Now()
	deadline := createdAt.Add(1 * time.Hour)
	userID := domain_user.UserID(1)
	listID := domain_list.ListID(1)

	tasks := []domain_task.Task{
		{
			ID:          1,
			Title:       "q",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
	}

	repo := NewMockTaskRepository(t)
	importer := task_importer.NewTaskImporter(limit, timeout)
	service := NewTaskService(repo, importer)

	cases := []struct {
		name     string
		input    []string
		expected []domain_task.Task
		err      error
	}{
		{
			name:     "Empty input",
			input:    make([]string, 0),
			expected: nil,
			err:      core_errors.ErrInvalidArgs,
		},
		{
			name:     "Not HTTP URL",
			input:    []string{"test", "foo"},
			expected: nil,
			err:      core_errors.ErrInvalidArgs,
		},
		{
			name:     "Valid input",
			input:    []string{"https://api.npoint.io/63ef7df6737d61361966/"},
			expected: tasks,
			err:      nil,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()

			if c.expected != nil {
				repo.EXPECT().
					Import(
						mock.Anything,
						listID,
						userID,
						mock.AnythingOfType("[]domain_task.Task"),
					).
					Return(c.expected, nil)
			}

			tasks, err := service.ImportTasks(ctx, listID, userID, c.input)
			require.ErrorIs(t, err, c.err)

			require.Equal(t, c.expected, tasks)

		})
	}
}

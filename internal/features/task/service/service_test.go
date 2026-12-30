package task_service

import (
	"context"
	"testing"
	"time"

	"github.com/Vidzher/todo-service/internal/core/domain"
	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAddTask(t *testing.T) {
	createdAt := time.Now()
	deadline := createdAt.Add(1 * time.Hour)
	userID := domain_user.UserID(1)
	listID := domain_list.ListID(1)

	repo := NewMockTaskRepository(t)
	service := NewTaskService(repo, nil)

	cases := []struct {
		name     string
		input    domain_task.Task
		expected domain_task.Task
		err      error
	}{
		{
			name: "Create task",
			input: domain_task.Task{
				ID:          domain.UninitializedID,
				Title:       "q",
				IsCompleted: false,
				CreatedAt:   createdAt,
				CompletedAt: nil,
				Deadline:    domain_task.NewDeadline(deadline),
				Priority:    domain_task.NewPriority(domain_task.Medium),
			},
			expected: domain_task.Task{
				ID:          1,
				Title:       "q",
				IsCompleted: false,
				CreatedAt:   createdAt,
				CompletedAt: nil,
				Deadline:    domain_task.NewDeadline(deadline),
				Priority:    domain_task.NewPriority(domain_task.Medium),
			},
			err: nil,
		},
		{
			name: "Invalid arguments",
			input: domain_task.Task{
				ID:          domain.UninitializedID,
				Title:       "q",
				IsCompleted: false,
				CreatedAt:   createdAt,
				CompletedAt: nil,
				Deadline:    domain_task.NewDeadline(deadline.AddDate(0, 0, -1)),
				Priority:    domain_task.NewPriority(domain_task.Unspecified),
			},
			expected: domain_task.Task{},
			err:      core_errors.ErrInvalidArgs,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			if c.err == nil {
				repo.EXPECT().
					Add(mock.Anything, listID, userID, c.input).
					Return(c.expected, nil)
			}

			res, err := service.Add(context.Background(), listID, userID, c.input)
			require.ErrorIs(t, err, c.err)

			require.Equal(t, c.expected, res)
		})
	}
}

func TestDoneTask(t *testing.T) {
	userID := domain_user.UserID(1)
	listID := domain_list.ListID(1)

	repo := NewMockTaskRepository(t)
	service := NewTaskService(repo, nil)

	cases := []struct {
		name     string
		input    int
		expected []domain_task.Task
		err      error
	}{
		{
			name:  "Done task",
			input: 1,
			err:   nil,
		},
		{
			name:  "Wrong task ID",
			input: 2,
			err:   core_errors.ErrNotFound,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo.EXPECT().
				Done(mock.Anything, listID, userID, c.input).
				Return(c.err)

			err := service.Done(context.Background(), listID, userID, c.input)
			require.ErrorIs(t, err, c.err)
		})
	}
}

func TestDeleteTask(t *testing.T) {
	userID := domain_user.UserID(1)
	listID := domain_list.ListID(1)

	repo := NewMockTaskRepository(t)
	service := NewTaskService(repo, nil)

	cases := []struct {
		name  string
		input int
		err   error
	}{
		{
			name:  "Delete task",
			input: 1,
			err:   nil,
		},
		{
			name:  "Wrong task ID",
			input: 2,
			err:   core_errors.ErrNotFound,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo.EXPECT().
				Delete(mock.Anything, listID, userID, c.input).
				Return(c.err)

			err := service.Delete(context.Background(), listID, userID, c.input)
			require.ErrorIs(t, err, c.err)
		})
	}
}

package task_service

import (
	"context"
	"testing"
	"time"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/Vidzher/todo-service/internal/pagination"
	mock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type filterParams struct {
	col     string
	sortdir string
	cond    string
}

type pageParams struct {
	limit  int
	offset int
}

func TestListPage(t *testing.T) {
	createdAt := time.Now()
	deadline := createdAt.Add(1 * time.Hour)
	defaultLimit := 5
	maxLimit := 10

	userID := domain_user.UserID(1)
	listID := domain_list.ListID(1)

	tasksList := []domain_task.Task{
		{
			ID:          1,
			Title:       "q",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          2,
			Title:       "w",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          3,
			Title:       "e",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          4,
			Title:       "r",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          5,
			Title:       "t",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          6,
			Title:       "a",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          7,
			Title:       "s",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          8,
			Title:       "d",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          9,
			Title:       "f",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          10,
			Title:       "g",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
	}

	repo := NewMockTaskRepository(t)
	service := NewTaskService(repo, nil)

	cases := []struct {
		name         string
		filterParams filterParams
		pageParams   pageParams
		expected     pagination.Page[domain_task.Task]
		err          error
		hasMore      bool
	}{
		{
			name:         "Get paginated list",
			filterParams: filterParams{},
			pageParams:   pageParams{limit: 6, offset: 0},
			expected: pagination.Page[domain_task.Task]{
				Items:   tasksList[:6],
				Limit:   6,
				Offset:  0,
				HasMore: true,
			},
			hasMore: true,
			err:     nil,
		},
		{
			name:         "Deafult limit",
			filterParams: filterParams{},
			pageParams:   pageParams{limit: 0, offset: 0},
			expected: pagination.Page[domain_task.Task]{
				Items:   tasksList[:5],
				Limit:   5,
				Offset:  0,
				HasMore: true,
			},
			hasMore: true,
			err:     nil,
		},
		{
			name:         "Max limit",
			filterParams: filterParams{},
			pageParams:   pageParams{limit: 11, offset: 0},
			expected: pagination.Page[domain_task.Task]{
				Items:   nil,
				Limit:   10,
				Offset:  0,
				HasMore: false,
			},
			hasMore: false,
			err:     core_errors.ErrInvalidArgs,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo.EXPECT().
				List(
					mock.Anything,
					listID,
					userID,
					c.pageParams.limit,
					c.pageParams.offset,
				).
				Return(tasksList, nil)

			res, err := service.ListPage(
				context.Background(),
				listID,
				userID,
				c.filterParams.col,
				c.filterParams.sortdir,
				c.filterParams.cond,
				c.pageParams.limit,
				c.pageParams.offset,
			)
			require.ErrorIs(t, err, c.err)

			require.Equal(t, c.expected.Items, res.Items)
			require.Equal(t, c.pageParams.offset, res.Offset)
			require.Equal(t, c.hasMore, res.HasMore)

			if c.pageParams.limit > maxLimit {
				require.NotEqual(t, c.pageParams.limit, res.Limit)
			} else if c.pageParams.limit < defaultLimit {
				require.NotEqual(t, c.pageParams.limit, res.Limit)
				require.Equal(t, defaultLimit, res.Limit)
			} else {
				require.Equal(t, c.pageParams.limit, res.Limit)
			}
		})
	}
}

func BenchmarkListPage(b *testing.B) {
	createdAt := time.Now()
	deadline := createdAt.Add(1 * time.Hour)

	userID := domain_user.UserID(1)
	listID := domain_list.ListID(1)

	tasksList := []domain_task.Task{
		{
			ID:          1,
			Title:       "q",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          2,
			Title:       "w",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          3,
			Title:       "e",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          4,
			Title:       "r",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          5,
			Title:       "t",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          6,
			Title:       "a",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          7,
			Title:       "s",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          8,
			Title:       "d",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          9,
			Title:       "f",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
		{
			ID:          10,
			Title:       "g",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    domain_task.NewDeadline(deadline),
			Priority:    domain_task.NewPriority(domain_task.Medium),
		},
	}

	repo := NewMockTaskRepository(b)
	service := NewTaskService(repo, nil)

	b.ReportAllocs()
	b.ResetTimer()

	repo.EXPECT().
		List(
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return(tasksList, nil)

	for i := 0; i < b.N; i++ {

		_, _ = service.ListPage(
			context.Background(),
			listID,
			userID,
			"",
			"",
			"",
			5,
			0,
		)
	}
}

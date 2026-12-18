package notification_service

import (
	"context"
	"sync"
	"testing"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	notification_mailer "github.com/Vidzher/todo-service/internal/features/notification/mailer"
	mock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNotificationRace(t *testing.T) {
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	goroutines := 100
	duration := 1 * time.Second
	workers := 5
	expectedCount := 1

	createdAt := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

	var tasks = []domain_task.Task{
		{
			ID:          1,
			Title:       "Test",
			IsCompleted: false,
			CreatedAt:   createdAt,
			CompletedAt: nil,
			Deadline:    createdAt.Add(1 * time.Hour),
			Priority:    2,
		},
	}

	logger := &core_logger.Logger{Logger: zap.NewNop()}

	tRepo := NewMockTaskRepository(t)
	mailer := notification_mailer.NewMailer(workers)
	service := NewNotificationService(tRepo, mailer, logger)

	tRepo.EXPECT().
		DueTime(
			mock.Anything,
			mock.AnythingOfType("time.Time"),
			mock.AnythingOfType("time.Time"),
		).
		Return(tasks, nil)

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			service.Run(ctx, duration)
		}()
	}

	wg.Wait()

	require.Equal(t, expectedCount, len(service.sentTasks))
}

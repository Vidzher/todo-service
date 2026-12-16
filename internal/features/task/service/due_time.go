package task_service

import (
	"context"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

func (s *TaskService) DueTime(
	ctx context.Context,
	now time.Time,
) ([]domain_task.Task, error) {
	return s.tRepo.DueTime(ctx, now, now.Add(time.Hour))
}

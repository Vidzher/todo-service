package task_service

import (
	"context"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

func (s *TaskService) ImportTasks(ctx context.Context, userID int, urls []string) ([]domain_task.Task, error) {
	importedTasks, err := s.importer.Import(ctx, urls)
	if err != nil {
		return nil, err
	}
	tasks, err := s.tRepo.Import(ctx, userID, importedTasks)

	return tasks, err
}

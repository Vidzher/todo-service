package task_service

import (
	"context"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *TaskService) ImportTasks(ctx context.Context, userID domain_user.UserID, urls []string) ([]domain_task.Task, error) {
	importedTasks, err := s.importer.Import(ctx, urls)
	if err != nil {
		return nil, err
	}
	tasks, err := s.tRepo.Import(ctx, userID, importedTasks)

	return tasks, err
}

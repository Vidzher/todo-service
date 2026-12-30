package task_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *TaskService) Add(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
	task domain_task.Task,
) (domain_task.Task, error) {
	if err := task.Validate(); err != nil {
		return domain_task.Task{}, err
	}

	task, err := s.tRepo.Add(ctx, listID, userID, task)
	if err != nil {
		return domain_task.Task{}, err
	}

	return task, nil
}

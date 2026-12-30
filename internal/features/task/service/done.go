package task_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *TaskService) Done(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
	taskID int,
) error {
	return s.tRepo.Done(ctx, listID, userID, taskID)
}

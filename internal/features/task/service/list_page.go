package task_service

import (
	"context"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	"github.com/Vidzher/todo-service/internal/pagination"
)

func (s *TaskService) ListPage(
	ctx context.Context,
	userID domain_user.UserID,
	col, sortdir, cond string,
	limit, offset int,
) (pagination.Page[domain_task.Task], error) {
	tasks, err := s.List(ctx, userID, col, sortdir, cond)
	if err != nil {
		return pagination.Page[domain_task.Task]{}, err
	}

	return pagination.NewPage(tasks, limit, offset)
}

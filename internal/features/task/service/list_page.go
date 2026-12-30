package task_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	"github.com/Vidzher/todo-service/internal/pagination"
)

func (s *TaskService) ListPage(
	ctx context.Context,
	listID domain_list.ListID,
	userID domain_user.UserID,
	col, sortdir, cond string,
	limit, offset int,
) (pagination.Page[domain_task.Task], error) {
	tasks, err := s.List(ctx, listID, userID, limit, offset)
	if err != nil {
		return pagination.Page[domain_task.Task]{}, err
	}

	return pagination.NewPage(tasks, limit, offset)
}

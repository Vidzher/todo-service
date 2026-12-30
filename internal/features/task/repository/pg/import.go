package task_repository_pg

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

// Import implements [task_service.TaskRepository].
func (r *TaskRepository) Import(ctx context.Context, listID domain_list.ListID, userID domain_user.UserID, data []domain_task.Task) ([]domain_task.Task, error) {
	panic("unimplemented")
}

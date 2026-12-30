package task_repository_pg

import (
	"context"
	"time"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

// DueTime implements [task_service.TaskRepository].
func (r *TaskRepository) DueTime(ctx context.Context, listID domain_list.ListID, userID domain_user.UserID, from time.Time, to time.Time) ([]domain_task.Task, error) {
	panic("unimplemented")
}

package task_service

import (
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	"github.com/Vidzher/todo-service/internal/pagination"
)

func (s *TaskService) ListPage(
	col, sortdir, cond string,
	limit, offset int,
) (pagination.Page[domain_task.Task], error) {
	tasks, err := s.List(col, sortdir, cond)
	if err != nil {
		return pagination.Page[domain_task.Task]{}, err
	}

	return pagination.NewPage(tasks, limit, offset)
}

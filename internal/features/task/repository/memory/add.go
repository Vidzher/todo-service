package task_repository_memory

import domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"

func (r *TaskRepository) Add(task domain_task.Task) (domain_task.Task, error) {
	if len(r.storage) == 0 {
		task.ID = 1
	} else {
		task.ID = r.storage[len(r.storage)-1].ID + 1
	}

	r.storage = append(r.storage, task)
	return task, nil
}

package task_manager

import (
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskManager struct {
	taskRepo TaskRepository
}

type TaskRepository interface {
	Add(task domain_task.Task) error
	List(col, sortdir, condition *string) ([]domain_task.Task, error)
	Done(taskID int) error
	Delete(taskID int) error
}

func NewTaskManager(taskRepo TaskRepository) *TaskManager {
	return &TaskManager{taskRepo: taskRepo}
}

func (t *TaskManager) Add(
	title string,
	priority domain_task.Priority,
	deadline time.Time,
) error {
	task := domain_task.NewTask(title, deadline, priority)

	if err := t.taskRepo.Add(task); err != nil {
		return err
	}

	return nil
}

func (t *TaskManager) List(col, sortdir, condition string) ([]domain_task.Task, error) {
	return t.taskRepo.List(&col, &sortdir, &condition)
}

func (t *TaskManager) Done(taskID int) error {
	return t.taskRepo.Done(taskID)
}

func (t *TaskManager) Delete(taskID int) error {
	return t.taskRepo.Delete(taskID)
}

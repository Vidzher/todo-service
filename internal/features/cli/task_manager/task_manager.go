package task_manager

import "fmt"

type TaskManager struct {
	taskRepo TaskRepository
}

type TaskRepository interface{}

func NewTaskManager(taskRepo TaskRepository) *TaskManager {
	return &TaskManager{
		taskRepo: taskRepo,
	}
}

func (t *TaskManager) Add(title, priority, deadline string) {
	fmt.Printf("Added new task: %s, %s, %s", title, priority, deadline)
}

func (t *TaskManager) List() {
}

func (t *TaskManager) Done() {
}

func (t *TaskManager) Delete() {
}

package task_handler

import (
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskDTO struct {
	ID          int                      `json:"id"`
	Title       string                   `json:"title"`
	IsCompleted bool                     `json:"completed"`
	CreatedAt   time.Time                `json:"createdAt"`
	CompletedAt *time.Time               `json:"completedAt"`
	Deadline    time.Time                `json:"deadline"`
	Priority    domain_task.PriorityEnum `json:"priority"`
}

func ToDTO(task domain_task.Task) TaskDTO {
	return TaskDTO{
		ID:          task.ID,
		Title:       task.Title,
		IsCompleted: task.IsCompleted,
		CreatedAt:   task.CreatedAt,
		CompletedAt: task.CompletedAt,
		Deadline:    task.Deadline.Value(),
		Priority:    task.Priority.Value(),
	}
}

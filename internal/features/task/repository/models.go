package task_repository

import (
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type TaskModel struct {
	ID          int
	Title       string
	IsCompleted bool
	CreatedAt   time.Time
	CompletedAt *time.Time
	Deadline    time.Time
	Priority    domain_task.PriorityEnum
}

func ToModel(task domain_task.Task) TaskModel {
	return TaskModel{
		ID:          task.ID,
		Title:       task.Title,
		IsCompleted: task.IsCompleted,
		CreatedAt:   task.CreatedAt,
		CompletedAt: task.CompletedAt,
		Deadline:    task.Deadline.Value(),
		Priority:    task.Priority.Value(),
	}
}

func ToDomain(task TaskModel) domain_task.Task {
	return domain_task.Task{
		ID:          task.ID,
		Title:       task.Title,
		IsCompleted: task.IsCompleted,
		CreatedAt:   task.CreatedAt,
		CompletedAt: task.CompletedAt,
		Deadline:    domain_task.NewDeadline(task.Deadline),
		Priority:    domain_task.NewPriority(task.Priority),
	}
}

func ToDomains(models []TaskModel) []domain_task.Task {
	domains := make([]domain_task.Task, len(models))

	for i, model := range models {
		domains[i] = domain_task.Task{
			ID:          model.ID,
			Title:       model.Title,
			IsCompleted: model.IsCompleted,
			CreatedAt:   model.CreatedAt,
			CompletedAt: model.CompletedAt,
			Deadline:    domain_task.NewDeadline(model.Deadline),
			Priority:    domain_task.NewPriority(model.Priority),
		}
	}

	return domains
}

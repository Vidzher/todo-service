package domain_task

import (
	"time"
)

type Task struct {
	ID          string
	Title       string
	IsCompleted bool
	CreatedAt   time.Time
	CompletedAt *time.Time
	Deadline    time.Time
	Priority    any // high, medium, low
}

func NewTask(
	title string,
	deadline time.Time,
	priority any,
) *Task {
	return &Task{
		ID:          "1",
		Title:       title,
		IsCompleted: false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
		Deadline:    deadline,
		Priority:    priority,
	}
}

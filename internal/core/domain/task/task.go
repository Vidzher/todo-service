package domain_task

import (
	"time"
)

type Priority int8

const (
	Unspecified Priority = iota
	Low
	Medium
	High
)

type Task struct {
	ID          int
	Title       string
	IsCompleted bool
	CreatedAt   time.Time
	CompletedAt *time.Time
	Deadline    time.Time
	Priority    Priority // high, medium, low
}

func NewTask(
	title string,
	deadline time.Time,
	priority Priority,
) Task {
	return Task{
		ID:          0,
		Title:       title,
		IsCompleted: false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
		Deadline:    deadline,
		Priority:    priority,
	}
}

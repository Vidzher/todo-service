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
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	IsCompleted bool       `json:"completed"`
	CreatedAt   time.Time  `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt"`
	Deadline    time.Time  `json:"deadline"`
	Priority    Priority   `json:"priority"`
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

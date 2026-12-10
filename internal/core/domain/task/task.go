package domain_task

import (
	"time"

	"github.com/Vidzher/todo-service/internal/core/domain"
)

type Priority int8

const (
	Unspecified Priority = iota
	Low
	Medium
	High
)

func (p Priority) IsValid() bool {
	switch p {
	case Low:
		return true

	case Medium:
		return true

	case High:
		return true

	default:
		return false
	}
}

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
		ID:          domain.UninitializedID,
		Title:       title,
		IsCompleted: false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
		Deadline:    deadline,
		Priority:    priority,
	}
}

func (t *Task) Clone() Task {
	clone := t

	if t.CompletedAt != nil {
		completedAt := *t.CompletedAt
		clone.CompletedAt = &completedAt
	}

	return *clone
}

type ListConfig struct {
	Col     string
	Sortdir string
	Cond    string
}

type ListOptions func(*ListConfig)

func WithSort(col, dir string) ListOptions {
	return func(c *ListConfig) {
		c.Col = col
		c.Sortdir = dir
	}
}

func WithFilter(col, condition string) ListOptions {
	return func(c *ListConfig) {
		c.Col = col
		c.Cond = condition
	}
}

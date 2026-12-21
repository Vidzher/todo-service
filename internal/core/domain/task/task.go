package domain_task

import (
	"time"

	"github.com/Vidzher/todo-service/internal/core/domain"
)

type PriorityEnum int

const (
	Unspecified PriorityEnum = iota
	Low
	Medium
	High
)

type Priority struct {
	value PriorityEnum
}

func NewPriority(value PriorityEnum) Priority {
	switch value {
	case Low:
		return Priority{value: Low}

	case Medium:
		return Priority{value: Medium}

	case High:
		return Priority{value: High}

	default:
		return Priority{value: Unspecified}
	}
}

func (p Priority) Value() PriorityEnum {
	return p.value
}

func (p Priority) IsValid() bool {
	switch p.value {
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

type Deadline struct {
	value time.Time
}

func NewDeadline(deadline time.Time) Deadline {
	return Deadline{value: deadline}
}

func (d Deadline) Value() time.Time {
	return d.value
}

func (d Deadline) Compare(deadline Deadline) int {
	return d.value.Compare(deadline.Value())
}

func (d Deadline) Equal(deadline Deadline) bool {
	return d.value.Equal(deadline.Value())
}

type Task struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	IsCompleted bool       `json:"completed"`
	CreatedAt   time.Time  `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt"`
	Deadline    Deadline   `json:"deadline"`
	Priority    Priority   `json:"priority"`
}

func NewTask(
	title string,
	deadline time.Time,
	priority PriorityEnum,
) Task {
	return Task{
		ID:          domain.UninitializedID,
		Title:       title,
		IsCompleted: false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
		Deadline:    NewDeadline(deadline),
		Priority:    NewPriority(priority),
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

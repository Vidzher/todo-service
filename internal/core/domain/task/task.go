package domain_task

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Vidzher/todo-service/internal/core/domain"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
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
	ID          int
	Title       string
	IsCompleted bool
	CreatedAt   time.Time
	CompletedAt *time.Time
	Deadline    Deadline
	Priority    Priority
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
	clone := *t

	if t.CompletedAt != nil {
		completedAt := *t.CompletedAt
		clone.CompletedAt = &completedAt
	}

	return clone
}

func (t *Task) Validate() error {
	var errs []error
	if strings.TrimSpace(t.Title) == "" ||
		len(strings.TrimSpace(t.Title)) < 1 ||
		len(strings.TrimSpace(t.Title)) > 50 {

		errs = append(errs, fmt.Errorf(
			"title must contains from 1 to 50 chars: %w",
			core_errors.ErrInvalidArgs,
		))
	}

	if !t.Priority.IsValid() {
		errs = append(errs, fmt.Errorf(
			"unspecified priroity: %w",
			core_errors.ErrInvalidArgs,
		))
	}

	if t.Deadline.Value().Before(time.Now()) {
		errs = append(errs, fmt.Errorf(
			"deadline is exceeded: %w",
			core_errors.ErrInvalidArgs,
		))
	}

	return errors.Join(errs...)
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

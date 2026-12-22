package pagination

import (
	"fmt"
	"slices"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

var (
	defaultLimit = 5
	maxLimit     = 10
)

type Page[T any] struct {
	Items   []T  `json:"items"`
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	HasMore bool `json:"hasMore"`
}

func NewPage[T any](items []T, limit, offset int) (Page[T], error) {
	if limit == 0 {
		limit = defaultLimit
	}

	if limit < 1 || limit > maxLimit {
		return Page[T]{}, fmt.Errorf(
			"limit must be in range from 1 to %d: %w",
			maxLimit,
			core_errors.ErrInvalidArgs,
		)
	}

	if offset < 0 {
		return Page[T]{}, fmt.Errorf(
			"offset must be a positive number: %w",
			core_errors.ErrInvalidArgs,
		)
	}

	left := len(items) - offset
	end := offset + min(limit, left)

	if offset >= len(items) {
		return Page[T]{}, nil
	}

	return Page[T]{
		Items:   slices.Clone(items[offset:end]),
		Limit:   limit,
		Offset:  offset,
		HasMore: left > limit,
	}, nil
}

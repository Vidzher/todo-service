package pagination

import "slices"

type Page[T any] struct {
	Items   []T  `json:"items"`
	Limit   int  `json:"-"`
	Offset  int  `json:"-"`
	HasMore bool `json:"hasMore"`
}

func NewPage[T any](items []T, limit, offset int) (Page[T], error) {
	left := len(items) - offset
	end := offset + min(limit, left)

	return Page[T]{
		Items:   slices.Clone(items[offset:end]),
		Limit:   limit,
		Offset:  offset,
		HasMore: left > limit,
	}, nil
}

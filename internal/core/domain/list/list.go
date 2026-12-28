package domain_list

import (
	"time"

	"github.com/Vidzher/todo-service/internal/core/domain"
)

type ListID int

type List struct {
	ID         ListID
	Name       string
	CreatedAt  time.Time
	ModifiedAt time.Time
}

func NewList(name string) List {
	return List{
		ID:         ListID(domain.UninitializedID),
		Name:       name,
		CreatedAt:  time.Now(),
		ModifiedAt: time.Now(),
	}
}

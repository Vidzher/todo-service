package domain_list

import (
	"time"

	"github.com/Vidzher/todo-service/internal/core/domain"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

type ListID int

type List struct {
	ID         ListID
	Name       string
	CreatedAt  time.Time
	ModifiedAt time.Time

	OwnerID domain_user.UserID
}

func NewList(name string, ownerID domain_user.UserID) List {
	return List{
		ID:         ListID(domain.UninitializedID),
		Name:       name,
		CreatedAt:  time.Now(),
		ModifiedAt: time.Now(),
		OwnerID:    ownerID,
	}
}

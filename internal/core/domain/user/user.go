package domain_user

import (
	"context"

	"github.com/Vidzher/todo-service/internal/core/domain"
)

type UserID int

func (uid UserID) ToString() string {
	return string(rune(uid))
}

type User struct {
	ID    UserID
	Name  string
	Email string
}

type contextKey string

const UserKey contextKey = "user"

func NewUser(id UserID, name, email string) User {
	return User{
		ID:    id,
		Name:  name,
		Email: email,
	}
}

func NewUserUninitialized(name, email string) User {
	return NewUser(UserID(domain.UninitializedID), name, email)
}

func FromContext(ctx context.Context) User {
	user, ok := ctx.Value(UserKey).(User)
	if !ok {
		panic("no user in context")
	}

	return user
}

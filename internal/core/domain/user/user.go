package domain_user

import (
	"context"

	"github.com/Vidzher/todo-service/internal/core/domain"
)

type User struct {
	ID    int
	Name  string
	Email string
}

type contextKey string

const UserKey contextKey = "user"

func NewUser(id int, name, email string) User {
	return User{
		ID:    id,
		Name:  name,
		Email: email,
	}
}

func NewUserUninitialized(name, email string) User {
	return NewUser(domain.UninitializedID, name, email)
}

func FromContext(ctx context.Context) *User {
	user, ok := ctx.Value("user").(*User)
	if !ok {
		panic("no user in context")
	}

	return user
}

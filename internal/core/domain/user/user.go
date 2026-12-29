package domain_user

import (
	"context"

	"github.com/Vidzher/todo-service/internal/core/domain"
)

type UserID int

func (uid UserID) ToString() string {
	return string(rune(uid))
}

type RoleEnum int

const (
	Unspecified RoleEnum = iota
	Viewer
	Editor
	Owner
)

type Role struct {
	value RoleEnum
}

func NewPriority(value RoleEnum) Role {
	switch value {
	case Viewer:
		return Role{value: Viewer}

	case Editor:
		return Role{value: Editor}

	case Owner:
		return Role{value: Owner}

	default:
		return Role{value: Unspecified}
	}
}

func (r Role) Value() RoleEnum {
	return r.value
}

func (r Role) IsValid() bool {
	switch r.value {
	case Viewer:
		return true

	case Editor:
		return true

	case Owner:
		return true

	default:
		return false
	}
}

type User struct {
	ID     UserID
	Name   string
	Email  string
	RoleID int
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

package domain_user

import "github.com/Vidzher/todo-service/internal/core/domain"

type User struct {
	ID    int
	Name  string
	Email string
}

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

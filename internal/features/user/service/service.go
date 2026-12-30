package user_service

import (
	"context"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

type UserService struct {
	uRepo UserRepository
}

type UserRepository interface {
	Create(ctx context.Context, user domain_user.User, hash string) (domain_user.User, error)
	GetByID(ctx context.Context, id domain_user.UserID) (domain_user.User, error)
}

func NewUserService(uRepo UserRepository) *UserService {
	return &UserService{uRepo: uRepo}
}

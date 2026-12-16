package user_service

import (
	"context"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

type UserService struct {
	uRepo UserRepository
}

type UserRepository interface {
	Create(user domain_user.User) (domain_user.User, error)
	List(limit, offset int) ([]domain_user.User, error)
	GetByID(ctx context.Context, id int) (domain_user.User, error)
}

func NewUserService(uRepo UserRepository) *UserService {
	return &UserService{uRepo: uRepo}
}

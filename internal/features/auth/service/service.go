package auth_service

import (
	"context"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

type AuthService struct {
	uRepo UserRepository
}

type UserRepository interface {
	GetByEmail(ctx context.Context, email, password string) (domain_user.User, error)
	Create(ctx context.Context, user domain_user.User, hash string) (domain_user.User, error)
}

func NewAuthService(uRepo UserRepository) *AuthService {
	return &AuthService{uRepo: uRepo}
}

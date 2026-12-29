package auth_service

import (
	"context"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *AuthService) Login(ctx context.Context, email, password string) (domain_user.User, error) {
	return s.uRepo.GetByEmail(ctx, email, password)
}

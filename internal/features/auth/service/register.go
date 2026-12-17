package auth_service

import (
	"context"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *AuthService) Register(ctx context.Context, name, email string) (domain_user.User, error) {
	rUser := domain_user.NewUserUninitialized(name, email)

	user, err := s.uRepo.Create(ctx, rUser)
	if err != nil {
		return domain_user.User{}, err
	}

	return user, nil
}

package auth_service

import (
	"context"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (s *AuthService) Register(
	ctx context.Context,
	name, email, password string,
) (domain_user.User, error) {
	hashedPassword, err := utils.HashString(password)
	if err != nil {
		return domain_user.User{}, err
	}
	rUser := domain_user.NewUserUninitialized(name, email)

	user, err := s.uRepo.Create(ctx, rUser, hashedPassword)
	if err != nil {
		return domain_user.User{}, err
	}

	return user, nil
}

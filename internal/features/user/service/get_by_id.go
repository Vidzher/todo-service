package user_service

import (
	"context"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (s *UserService) GetByID(ctx context.Context, id domain_user.UserID) (domain_user.User, error) {
	return s.uRepo.GetByID(ctx, id)
}

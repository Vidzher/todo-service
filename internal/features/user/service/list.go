package user_service

import (
	"context"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	"github.com/Vidzher/todo-service/internal/pagination"
)

func (s *UserService) List(ctx context.Context, limit, offset int) (pagination.Page[domain_user.User], error) {
	users, err := s.uRepo.List(ctx, limit, offset)
	if err != nil {
		return pagination.Page[domain_user.User]{}, err
	}

	return pagination.NewPage(users, limit, offset)
}

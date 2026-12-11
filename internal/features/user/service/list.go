package user_service

import (
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	"github.com/Vidzher/todo-service/internal/pagination"
)

func (s *UserService) List(limit, offset int) (pagination.Page[domain_user.User], error) {
	users, err := s.uRepo.List(limit, offset)
	if err != nil {
		return pagination.Page[domain_user.User]{}, err
	}

	return pagination.NewPage(users, limit, offset)
}

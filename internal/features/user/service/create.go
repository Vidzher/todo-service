package user_service

import domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"

func (s *UserService) Create(name, email string) (domain_user.User, error) {
	rUser := domain_user.NewUserUninitialized(name, email)

	user, err := s.uRepo.Create(rUser)
	if err != nil {
		return domain_user.User{}, err
	}

	return user, nil
}

package user_repository_json

import (
	"errors"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *UserRepository) Create(user domain_user.User) (domain_user.User, error) {
	var users []domain_user.User

	users, err := utils.ReadFile[domain_user.User](r.filePath)
	if err != nil {
		return domain_user.User{}, err
	}

	if len(users) == 0 {
		user.ID = 1
	} else {
		user.ID = users[len(users)-1].ID + 1
	}
	users = append(users, user)

	if err := utils.WriteToJSON(users, r.filePath); err != nil {
		return domain_user.User{}, errors.New("faile to write to JSON")
	}

	return user, nil
}

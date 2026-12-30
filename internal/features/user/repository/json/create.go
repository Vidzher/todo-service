package user_repository_json

import (
	"context"
	"errors"
	"fmt"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"github.com/Vidzher/todo-service/internal/utils"
)

func (r *UserRepository) Create(ctx context.Context, user domain_user.User, hash string) (domain_user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	var users []domain_user.User

	users, err := utils.ReadFile[domain_user.User](r.filePath)
	if err != nil {
		return domain_user.User{}, err
	}

	if ctx.Err() != nil {
		return domain_user.User{}, ctx.Err()
	}

	if len(users) == 0 {
		user.ID = 1
	} else {
		user.ID = users[len(users)-1].ID + 1
	}

	for _, u := range users {
		if ctx.Err() != nil {
			return domain_user.User{}, ctx.Err()
		}

		if err := validateUniqueEmail(user.Email, u); err != nil {
			return domain_user.User{}, fmt.Errorf("%w: user already exists", err)
		}
	}

	users = append(users, user)

	if ctx.Err() != nil {
		return domain_user.User{}, ctx.Err()
	}

	if err := utils.WriteToJSON(users, r.filePath); err != nil {
		return domain_user.User{}, errors.New("faile to write to JSON")
	}

	return user, nil
}

func validateUniqueEmail(email string, user domain_user.User) error {
	if user.Email == email {
		return core_errors.ErrInvalidArgs
	}

	return nil
}

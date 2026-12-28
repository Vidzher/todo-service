package user_repository_json

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func (r *UserRepository) GetByID(
	ctx context.Context,
	id domain_user.UserID,
) (domain_user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	var users []domain_user.User

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return domain_user.User{}, fmt.Errorf("cannot read file: %s", r.filePath)
		}

	} else if len(data) > 0 {
		if err := json.Unmarshal(data, &users); err != nil {
			return domain_user.User{}, fmt.Errorf("unmarshall %s: %w", r.filePath, err)
		}
	}

	if ctx.Err() != nil {
		return domain_user.User{}, ctx.Err()
	}

	var user domain_user.User
	found := false
	for i, u := range users {
		if ctx.Err() != nil {
			return domain_user.User{}, ctx.Err()
		}

		if u.ID == id {
			user = users[i]
			found = true
			break
		}
	}

	if !found {
		return domain_user.User{}, fmt.Errorf("%w: %d", core_errors.ErrNotFound, id)
	}

	return user, nil
}

package user_repository_json

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]domain_user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opTimeout)
	defer cancel()

	var users []domain_user.User

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("cannot read file: %s", r.filePath)
		}

	} else if len(data) > 0 {
		if err := json.Unmarshal(data, &users); err != nil {
			return nil, fmt.Errorf("unmarshall %s: %w", r.filePath, err)
		}
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return users, nil
}

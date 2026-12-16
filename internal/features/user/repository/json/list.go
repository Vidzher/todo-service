package user_repository_json

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

func (r *UserRepository) List(limit, offset int) ([]domain_user.User, error) {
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

	return users, nil
}

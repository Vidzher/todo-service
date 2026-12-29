package user_repository_pg

import (
	"context"
	"errors"
	"fmt"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	user_repository "github.com/Vidzher/todo-service/internal/features/user/repository"
	"github.com/jackc/pgx/v5"
)

func (r *UserRepository) GetByID(ctx context.Context, id domain_user.UserID) (domain_user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	query := `
		select id, name, email, role_id
		from todo.users
		where id=$1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var userModel user_repository.UserModel
	err := row.Scan(
		&userModel.ID,
		&userModel.Name,
		&userModel.Email,
		&userModel.RoleID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain_user.User{}, fmt.Errorf(
				"user with %d: %w",
				id,
				core_errors.ErrNotFound,
			)
		}

		return domain_user.User{}, fmt.Errorf("scan error: %w", err)
	}

	return domain_user.User{
		ID:     domain_user.UserID(userModel.ID),
		Name:   userModel.Name,
		Email:  userModel.Email,
		RoleID: userModel.RoleID,
	}, nil
}

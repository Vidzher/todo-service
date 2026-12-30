package user_repository_pg

import (
	"context"
	"fmt"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	user_repository "github.com/Vidzher/todo-service/internal/features/user/repository"
)

func (r *UserRepository) Create(
	ctx context.Context,
	userD domain_user.User,
	hash string,
) (domain_user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout)
	defer cancel()

	query := `
		insert into todo.users(name, email, password_hash, role_id)
		values($1, $2, $3, $4)
		returning id, name, email, password_hash, role_id
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		userD.Name,
		userD.Email,
		hash,
		domain_user.Viewer,
	)

	var userModel user_repository.UserModel
	err := row.Scan(
		&userModel.ID,
		&userModel.Name,
		&userModel.Email,
		&userModel.PasswordHash,
		&userModel.RoleID,
	)
	if err != nil {
		return domain_user.User{}, fmt.Errorf("scan error: %w", err)
	}

	return domain_user.User{
		ID:     domain_user.UserID(userModel.ID),
		Name:   userModel.Name,
		Email:  userModel.Email,
		RoleID: userModel.RoleID,
	}, nil
}

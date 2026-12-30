package user_repository_pg

import (
	core_pg "github.com/Vidzher/todo-service/internal/core/pg"
)

type UserRepository struct {
	pool *core_pg.Pool
}

func NewUserRepository(pool *core_pg.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

package list_repository_pg

import (
	core_pg "github.com/Vidzher/todo-service/internal/core/pg"
)

type ListRepository struct {
	pool *core_pg.Pool
}

func NewListRepository(pool *core_pg.Pool) *ListRepository {
	return &ListRepository{pool: pool}
}

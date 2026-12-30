package list_service

import (
	"context"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
)

func (s *ListService) Create(
	ctx context.Context,
	list domain_list.List,
) (domain_list.List, error) {
	list, err := s.lRepo.Create(ctx, list)
	if err != nil {
		return domain_list.List{}, err
	}

	return list, nil
}

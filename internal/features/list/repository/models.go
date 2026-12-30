package list_repository

import (
	"time"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
)

type ListModel struct {
	ID         int
	Name       string
	CreatedAt  time.Time
	ModifiedAt time.Time
	OwnerID    domain_user.UserID
}

func ToDomains(models []ListModel) []domain_list.List {
	domains := make([]domain_list.List, len(models))

	for i, model := range models {
		domains[i] = domain_list.List{
			ID:         domain_list.ListID(model.ID),
			Name:       model.Name,
			CreatedAt:  model.CreatedAt,
			ModifiedAt: model.ModifiedAt,
			OwnerID:    model.OwnerID,
		}
	}

	return domains
}

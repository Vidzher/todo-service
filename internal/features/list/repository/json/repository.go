package list_repository_json

import "time"

type ListRepository struct {
	filePath  string
	opTimeout time.Duration
}

func NewListRepository(filePath string, timeout time.Duration) *ListRepository {
	return &ListRepository{filePath: filePath, opTimeout: timeout}
}

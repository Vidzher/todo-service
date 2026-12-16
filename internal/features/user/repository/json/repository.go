package user_repository_json

import "time"

type UserRepository struct {
	filePath  string
	opTimeout time.Duration
}

func NewUserRepository(filePath string, timeout time.Duration) *UserRepository {
	return &UserRepository{filePath: filePath, opTimeout: timeout}
}

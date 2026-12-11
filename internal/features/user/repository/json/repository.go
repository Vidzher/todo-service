package user_repository_json

type UserRepository struct {
	filePath string
}

func NewUserRepository(filePath string) *UserRepository {
	return &UserRepository{filePath: filePath}
}

package user_repository

type UserModel struct {
	ID           int
	Name         string
	Email        string
	PasswordHash string
	RoleID       int
}

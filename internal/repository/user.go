package repository

type userRepository struct {
	// TODO : implement user related database operations here
}

type UserRepository interface {
}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

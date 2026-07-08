package usecase

type userUsecase struct {
	// TODO : implement user related business logic here
}

type UserUsecase interface {
}

func NewUserUsecase() UserUsecase {
	return &userUsecase{}
}

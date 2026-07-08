package usecase

type lendUsecase struct {
	// TODO : implement lend related business logic here
}

type LendUsecase interface{}

func NewLendUsecase() LendUsecase {
	return &lendUsecase{}
}

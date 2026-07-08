package repository

type lendRepository struct {
	// TODO : implement lend related database operations here
}

type LendRepository interface {
}

func NewLendRepository() LendRepository {
	return &lendRepository{}
}

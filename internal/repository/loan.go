package repository

type loanRepository struct {
	// TODO : implement loan related database operations here
}

type LoanRepository interface {
}

func NewLoanRepository() LoanRepository {
	return &loanRepository{}
}

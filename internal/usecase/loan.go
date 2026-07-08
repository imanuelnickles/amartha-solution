package usecase

type loanUsecase struct {
	// TODO : implement loan related business logic here
}

type LoanUsecase interface{}

func NewLoanUsecase() LoanUsecase {
	return &loanUsecase{}
}

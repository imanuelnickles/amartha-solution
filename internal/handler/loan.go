package handler

type loanHandler struct {
	// TODO : implement loan related APIs here
}

type LoanHandler interface {
}

func NewLoanHandler() LoanHandler {
	return &loanHandler{}
}

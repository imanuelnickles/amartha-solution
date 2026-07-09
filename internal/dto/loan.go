package dto

type ProposeLoanRequest struct {
	BorrowerID uint64 `json:"borrower_id"`
	Amount     uint64 `json:"amount"`
	Rate       uint32 `json:"rate"`
	Duration   uint32 `json:"duration"`
}

type ProposeLoanResponse struct {
	ID      uint64 `json:"loan_id"`
	Message string `json:"message"`
}

type SimulateLoanResponse struct {
	MonthlyPayment  uint64 `json:"monthly_payment"`
	TotalInterest   uint64 `json:"total_interest"`
	PrincipalAmount uint64 `json:"principal_amount"`
	TotalPayment    uint64 `json:"total_payment"`
}

type LoanStatusResponse struct {
	ID         uint64 `json:"id"`
	BorrowerID uint64 `json:"borrower_id"`
	Amount     uint64 `json:"amount"`
	Rate       uint32 `json:"rate"`
	Duration   uint32 `json:"duration"`
	Status     string `json:"status"`
}

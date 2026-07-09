package dto

type SimulateLendRequest struct {
	InvestorID uint64 `json:"investor_id" binding:"required"`
	LoanID     uint64 `json:"loan_id" binding:"required"`
	Amount     uint64 `json:"amount" binding:"required"`
}

type SimulateLendResponse struct {
	TotalProfit uint64 `json:"total_profit"`
	TotalEquity uint64 `json:"total_equity"`
}

type LendRequest struct {
	InvestorID uint64 `json:"investor_id" binding:"required"`
	LoanID     uint64 `json:"loan_id" binding:"required"`
	Amount     uint64 `json:"amount" binding:"required"`
}

type LendResponse struct {
	InvestorID  uint64 `json:"investor_id"`
	LoanID      uint64 `json:"loan_id"`
	Amount      uint64 `json:"amount"`
	TotalProfit uint64 `json:"total_profit"`
	TotalEquity uint64 `json:"total_equity"`
	Message     string `json:"message"`
}

package entity

type Lend struct {
	InvestorID  uint64
	LoanID      uint64
	Amount      uint64
	Duration    uint32
	ROI         uint32
	TotalProfit uint64
	TotalEquity uint64
}

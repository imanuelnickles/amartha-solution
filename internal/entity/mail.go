package entity

type AgreementMail struct {
	InvestorID  uint64
	LoanID      uint64
	Amount      uint64
	TotalProfit uint64
	TotalEquity uint64
	Rate        uint32
	Duration    uint32
}

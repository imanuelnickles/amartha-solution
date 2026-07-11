package entity

type AgreementMail struct {
	InvestorID   uint64
	Email        string
	LoanID       uint64
	Amount       uint64
	TotalProfit  uint64
	TotalEquity  uint64
	ROI          uint32
	Duration     uint32
	DocumentLink string
}

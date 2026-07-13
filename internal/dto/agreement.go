package dto

type AgreementItem struct {
	InvestorID uint64 `json:"investor_id"`
	Link       string `json:"link"`
}

type ListAgreementsResponse struct {
	LoanID     uint64          `json:"loan_id"`
	Agreements []AgreementItem `json:"agreements"`
}

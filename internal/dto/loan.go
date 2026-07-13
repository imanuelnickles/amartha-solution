package dto

import "mime/multipart"

type ProposeLoanRequest struct {
	BorrowerID uint64 `json:"borrower_id" binding:"required"`
	Amount     uint64 `json:"amount" binding:"required"`
	Rate       uint32 `json:"rate" binding:"required"`
	Duration   uint32 `json:"duration" binding:"required"`
}

type ProposeLoanResponse struct {
	ID      uint64 `json:"loan_id"`
	Message string `json:"message"`
}

type SimulateLoanResponse struct {
	MonthlyPayment  float64 `json:"monthly_payment"`
	TotalInterest   uint64  `json:"total_interest"`
	PrincipalAmount uint64  `json:"principal_amount"`
	TotalPayment    uint64  `json:"total_payment"`
}

type LoanStatusResponse struct {
	ID                  uint64 `json:"id"`
	BorrowerID          uint64 `json:"borrower_id"`
	Amount              uint64 `json:"amount"`
	Rate                uint32 `json:"rate"`
	ROI                 uint32 `json:"roi"`
	Duration            uint32 `json:"duration"`
	Status              string `json:"status"`
	AgreementLetterLink string `json:"agreement_letter_link,omitempty"`
}

type ApproveProposedLoanRequest struct {
	Image   *multipart.FileHeader `form:"image" binding:"required"`
	StaffID uint64                `form:"staff_id" binding:"required"`
	LoanID  uint64                `form:"loan_id" binding:"required"`
	Date    string                `form:"date" binding:"required"`
}

type DisburseLoanRequest struct {
	Image            *multipart.FileHeader `form:"image" binding:"required"`
	StaffID          uint64                `form:"staff_id" binding:"required"`
	LoanID           uint64                `form:"loan_id" binding:"required"`
	DisbursementDate string                `form:"disbursement_date" binding:"required"`
}

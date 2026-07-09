package entity

import (
	"time"
)

type Loan struct {
	ID                         uint64
	BorrowerID                 uint64
	Amount                     uint64
	Rate                       uint32
	Duration                   uint32
	Status                     Status
	ProposeDate                time.Time
	StaffID                    uint64
	StaffProofImagePath        string
	ApprovalDate               time.Time
	BorrowerSignatureImagePath string
	DisbursementDate           time.Time
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
}

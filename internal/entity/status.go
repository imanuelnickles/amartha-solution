package entity

type Status string

const (
	StatusProposed  Status = "proposed"
	StatusApproved  Status = "approved"
	StatusInvested  Status = "invested"
	StatusDisbursed Status = "disbursed"
)

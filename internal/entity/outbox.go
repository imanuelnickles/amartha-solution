package entity

import "time"

type OutboxStatus string

const (
	OutboxStatusPending    OutboxStatus = "pending"
	OutboxStatusProcessing OutboxStatus = "processing"
	OutboxStatusSent       OutboxStatus = "sent"
	OutboxStatusFailed     OutboxStatus = "failed"
)

const OutboxEventLoanInvestedAgreement = "loan.invested.agreement"

type OutboxEvent struct {
	ID         uint64
	EventType  string
	InvestorID uint64
	LoanID     uint64
	Status     OutboxStatus
	Attempts   int
	LastError  string
	CreatedAt  time.Time
	SentAt     time.Time
}

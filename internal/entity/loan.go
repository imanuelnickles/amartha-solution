package entity

import (
	"time"
)

type Loan struct {
	ID         uint64
	BorrowerID uint64
	Amount     uint64
	Rate       uint32
	Duration   uint32
	Status     Status
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

package entity

type Status string

const (
	StatusProposed  Status = "proposed"
	StatusApproved  Status = "approved"
	StatusInvested  Status = "invested"
	StatusDisbursed Status = "disbursed"
)

// proposed -> approved -> invested -> disbursed.
var statusOrder = map[Status]int{
	StatusProposed:  0,
	StatusApproved:  1,
	StatusInvested:  2,
	StatusDisbursed: 3,
}

func (s Status) CanTransitionTo(next Status) bool {
	current, ok := statusOrder[s]
	if !ok {
		return false
	}
	target, ok := statusOrder[next]
	if !ok {
		return false
	}
	return target == current+1
}

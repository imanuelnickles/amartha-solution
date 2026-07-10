package entity

import (
	"time"
)

type Role int

const (
	RoleBorrower Role = iota + 1
	RoleInvestor
	RoleStaff
)

var roleNames = map[Role]string{
	RoleBorrower: "borrower",
	RoleInvestor: "investor",
	RoleStaff:    "staff",
}

func (r Role) String() string {
	if name, ok := roleNames[r]; ok {
		return name
	}
	return "unknown"
}

type User struct {
	ID        uint64
	Email     string
	Role      Role
	CreatedAt time.Time
	UpdatedAt time.Time
}

func IsEligibleRole(targetRole Role, roles []Role) bool {
	for _, role := range roles {
		if targetRole == role {
			return true
		}
	}
	return false
}

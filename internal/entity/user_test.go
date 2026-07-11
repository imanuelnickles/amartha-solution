package entity_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
)

func TestRoleString(t *testing.T) {
	testCases := []struct {
		title    string
		role     entity.Role
		expected string
	}{
		{title: "borrower", role: entity.RoleBorrower, expected: "borrower"},
		{title: "investor", role: entity.RoleInvestor, expected: "investor"},
		{title: "staff", role: entity.RoleStaff, expected: "staff"},
		{title: "unknown role", role: entity.Role(0), expected: "unknown"},
		{title: "out of range role", role: entity.Role(99), expected: "unknown"},
	}

	for _, test := range testCases {
		t.Run(test.title, func(t *testing.T) {
			assert.Equal(t, test.expected, test.role.String())
		})
	}
}

func TestIsEligibleRole(t *testing.T) {
	testCases := []struct {
		title    string
		target   entity.Role
		roles    []entity.Role
		expected bool
	}{
		{
			title:    "role is in the list",
			target:   entity.RoleInvestor,
			roles:    []entity.Role{entity.RoleInvestor, entity.RoleStaff},
			expected: true,
		},
		{
			title:    "role is not in the list",
			target:   entity.RoleBorrower,
			roles:    []entity.Role{entity.RoleInvestor, entity.RoleStaff},
			expected: false,
		},
		{
			title:    "empty list",
			target:   entity.RoleBorrower,
			roles:    []entity.Role{},
			expected: false,
		},
		{
			title:    "single matching role",
			target:   entity.RoleStaff,
			roles:    []entity.Role{entity.RoleStaff},
			expected: true,
		},
	}

	for _, test := range testCases {
		t.Run(test.title, func(t *testing.T) {
			assert.Equal(t, test.expected, entity.IsEligibleRole(test.target, test.roles))
		})
	}
}

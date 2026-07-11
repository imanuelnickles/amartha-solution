package entity_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
)

func TestStatusCanTransitionTo(t *testing.T) {
	testCases := []struct {
		title    string
		current  entity.Status
		next     entity.Status
		expected bool
	}{
		{title: "proposed to approved", current: entity.StatusProposed, next: entity.StatusApproved, expected: true},
		{title: "approved to invested", current: entity.StatusApproved, next: entity.StatusInvested, expected: true},
		{title: "invested to disbursed", current: entity.StatusInvested, next: entity.StatusDisbursed, expected: true},
		{title: "skip a step is not allowed", current: entity.StatusProposed, next: entity.StatusInvested, expected: false},
		{title: "backward transition is not allowed", current: entity.StatusApproved, next: entity.StatusProposed, expected: false},
		{title: "same status is not allowed", current: entity.StatusApproved, next: entity.StatusApproved, expected: false},
		{title: "disbursed has no next", current: entity.StatusDisbursed, next: entity.StatusDisbursed, expected: false},
		{title: "unknown current status", current: entity.Status("unknown"), next: entity.StatusApproved, expected: false},
		{title: "unknown next status", current: entity.StatusProposed, next: entity.Status("unknown"), expected: false},
	}

	for _, test := range testCases {
		t.Run(test.title, func(t *testing.T) {
			assert.Equal(t, test.expected, test.current.CanTransitionTo(test.next))
		})
	}
}

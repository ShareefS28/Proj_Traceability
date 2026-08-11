package domain

import "testing"

func TestCanTransition(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want bool
	}{
		{"draft to pending", FarmStatusDraft, FarmStatusPendingVerify, true},
		{"pending to approved", FarmStatusPendingVerify, FarmStatusApproved, true},
		{"pending back to draft", FarmStatusPendingVerify, FarmStatusDraft, true},
		{"approved to active", FarmStatusApproved, FarmStatusActive, true},
		{"active to suspended", FarmStatusActive, FarmStatusSuspended, true},
		{"suspended to active", FarmStatusSuspended, FarmStatusActive, true},
		{"non_rubber to archived", FarmStatusNonRubber, FarmStatusArchived, true},
		{"young to mature", FarmStatusYoungRubber, FarmStatusMatureRubber, true},

		{"draft to active (invalid)", FarmStatusDraft, FarmStatusActive, false},
		{"draft to approved (invalid)", FarmStatusDraft, FarmStatusApproved, false},
		{"archived to anything (invalid)", FarmStatusArchived, FarmStatusActive, false},
		{"active to archived (invalid)", FarmStatusActive, FarmStatusArchived, false},
		{"approved to draft (invalid)", FarmStatusApproved, FarmStatusDraft, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanTransition(tt.from, tt.to); got != tt.want {
				t.Errorf("CanTransition(%q, %q) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestTransitionNeedsApproval(t *testing.T) {
	tests := []struct {
		to   string
		want bool
	}{
		{FarmStatusApproved, true},
		{FarmStatusArchived, true},
		{FarmStatusActive, false},
		{FarmStatusPendingVerify, false},
		{FarmStatusSuspended, false},
	}

	for _, tt := range tests {
		t.Run(tt.to, func(t *testing.T) {
			if got := TransitionNeedsApproval(tt.to); got != tt.want {
				t.Errorf("TransitionNeedsApproval(%q) = %v, want %v", tt.to, got, tt.want)
			}
		})
	}
}

func TestAllowedTransitions(t *testing.T) {
	got := AllowedTransitions(FarmStatusDraft)
	if len(got) != 1 || got[0] != FarmStatusPendingVerify {
		t.Errorf("AllowedTransitions(draft) = %v, want [pending_verification]", got)
	}

	if len(AllowedTransitions(FarmStatusArchived)) != 0 {
		t.Errorf("AllowedTransitions(archived) should be empty")
	}
}

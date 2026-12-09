package db

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidateUserGamePlanFields(t *testing.T) {
	start := time.Date(2026, 12, 8, 23, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	end := time.Date(2026, 12, 8, 1, 0, 0, 0, time.UTC)
	previous := end.AddDate(0, 0, -1)
	for _, tc := range []struct {
		name    string
		plan    UserGamePlan
		invalid bool
	}{
		{"empty fields", UserGamePlan{}, false},
		{"same calendar day", UserGamePlan{PlannedStartDate: &start, PlannedEndDate: &end}, false},
		{"end only", UserGamePlan{PlannedEndDate: &end}, false},
		{"reversed dates", UserGamePlan{PlannedStartDate: &start, PlannedEndDate: &previous}, true},
		{"negative order", UserGamePlan{SortOrder: -1}, true},
		{"500 characters", UserGamePlan{Note: strings.Repeat("遊", 500)}, false},
		{"too long", UserGamePlan{Note: strings.Repeat("遊", 501)}, true},
		{"invalid UTF8", UserGamePlan{Note: string([]byte{0xff})}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateUserGamePlanFields(tc.plan)
			if tc.invalid {
				if !errors.Is(err, ErrInvalidUserGamePlan) {
					t.Fatalf("unexpected error: %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPlanDate(t *testing.T) {
	start := time.Date(2026, 12, 8, 23, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	if got := planDate(&start); got.Format(time.RFC3339) != "2026-12-08T00:00:00Z" || start.Hour() != 23 {
		t.Fatal("date normalization changed calendar date or input")
	}
	if planDate(nil) != nil {
		t.Fatal("nil date must remain nil")
	}
}

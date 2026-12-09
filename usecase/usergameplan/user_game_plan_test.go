package usergameplan

import (
	"errors"
	"kurohelperservice/db"
	"strings"
	"testing"
	"time"
)

func TestValidateChanges(t *testing.T) {
	start := time.Date(2026, 12, 8, 23, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	end := time.Date(2026, 12, 8, 1, 0, 0, 0, time.UTC)
	previous := end.AddDate(0, 0, -1)
	for _, tc := range []struct {
		name   string
		userID int
		inputs []PlanInput
		want   error
	}{
		{"missing owner", 0, nil, db.ErrParameterNotFound},
		{"nil is no-op", 1, nil, nil},
		{"empty is no-op", 1, []PlanInput{}, nil},
		{"missing mode", 1, []PlanInput{{GameErogsID: 3}}, ErrInvalidUserGamePlan},
		{"unknown mode", 1, []PlanInput{{Mode: "save"}}, ErrInvalidUserGamePlan},
		{"create with ID", 1, []PlanInput{{Mode: PlanModeCreate, ID: 1, GameErogsID: 3}}, ErrInvalidUserGamePlan},
		{"create missing game", 1, []PlanInput{{Mode: PlanModeCreate}}, nil},
		{"multiple creates", 1, []PlanInput{{Mode: PlanModeCreate, GameErogsID: 3}, {Mode: PlanModeCreate, GameErogsID: 3}}, nil},
		{"update without game", 1, []PlanInput{{Mode: PlanModeUpdate, ID: 1}}, nil},
		{"update missing ID", 1, []PlanInput{{Mode: PlanModeUpdate}}, nil},
		{"delete missing ID", 1, []PlanInput{{Mode: PlanModeDelete}}, nil},
		{"negative ID", 1, []PlanInput{{Mode: PlanModeDelete, ID: -1}}, nil},
		{"conflicting operations", 1, []PlanInput{{Mode: PlanModeUpdate, ID: 1}, {Mode: PlanModeDelete, ID: 1}}, ErrInvalidUserGamePlan},
		{"duplicate updates", 1, []PlanInput{{Mode: PlanModeUpdate, ID: 1}, {Mode: PlanModeUpdate, ID: 1}}, ErrInvalidUserGamePlan},
		{"delete ignores other fields", 1, []PlanInput{{Mode: PlanModeDelete, ID: 1, SortOrder: -1, Note: strings.Repeat("遊", 501), PlannedStartDate: &start, PlannedEndDate: &previous}}, nil},
		{"same calendar day", 1, []PlanInput{{Mode: PlanModeUpdate, ID: 1, PlannedStartDate: &start, PlannedEndDate: &end}}, nil},
		{"reversed dates", 1, []PlanInput{{Mode: PlanModeUpdate, ID: 1, PlannedStartDate: &start, PlannedEndDate: &previous}}, nil},
		{"negative order", 1, []PlanInput{{Mode: PlanModeUpdate, ID: 1, SortOrder: -1}}, nil},
		{"500 characters", 1, []PlanInput{{Mode: PlanModeCreate, GameErogsID: 3, Note: strings.Repeat("遊", 500)}}, nil},
		{"too long", 1, []PlanInput{{Mode: PlanModeUpdate, ID: 1, Note: strings.Repeat("遊", 501)}}, nil},
		{"invalid UTF8", 1, []PlanInput{{Mode: PlanModeUpdate, ID: 1, Note: string([]byte{0xff})}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateChanges(tc.userID, tc.inputs)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestApplyPlanChanges(t *testing.T) {
	t.Run("reject conflicting operations before database access", func(t *testing.T) {
		inputs := []PlanInput{
			{Mode: PlanModeCreate, GameErogsID: 3},
			{Mode: PlanModeUpdate, ID: 1},
			{Mode: PlanModeDelete, ID: 1},
		}
		results, err := ApplyPlanChanges(nil, 1, inputs)
		if !errors.Is(err, ErrInvalidUserGamePlan) || results != nil {
			t.Fatalf("got %v, %v", results, err)
		}
	})
	t.Run("empty inputs do not access database", func(t *testing.T) {
		for _, inputs := range [][]PlanInput{nil, {}} {
			results, err := ApplyPlanChanges(nil, 1, inputs)
			if err != nil || results == nil || len(results) != 0 {
				t.Fatalf("got %v, %v", results, err)
			}
		}
	})
}
func TestMakePlan(t *testing.T) {
	date := time.Date(2026, 12, 8, 23, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	input := PlanInput{Mode: PlanModeCreate, GameErogsID: 3, SortOrder: 42, PlannedStartDate: &date, Note: "備註"}
	plan := makePlan(7, input)
	if plan.UserID != 7 || plan.GameErogsID != 3 || plan.SortOrder != 42 || plan.Note != input.Note {
		t.Fatalf("unexpected plan: %#v", plan)
	}
	if !plan.PlannedStartDate.Equal(date) || date.Hour() != 23 {
		t.Fatal("mapping changed the date or input")
	}
	input = PlanInput{Mode: PlanModeUpdate, ID: 9, GameErogsID: 999}
	plan = makePlan(7, input)
	if plan.ID != 9 || plan.GameErogsID != 0 || plan.PlannedStartDate != nil || plan.PlannedEndDate != nil || plan.SortOrder != 0 || plan.Note != "" {
		t.Fatal("update must ignore game and preserve clearable zero values")
	}
}

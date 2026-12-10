package usergameplan

import (
	"errors"
	"kurohelperservice/db"
	"time"

	"gorm.io/gorm"
)

var ErrInvalidUserGamePlan = errors.New("usergameplan: 預定操作或批次 ID 不合法")

type PlanMode string

const (
	PlanModeCreate PlanMode = "create"
	PlanModeUpdate PlanMode = "update"
	PlanModeDelete PlanMode = "delete"
)

type PlanInput struct {
	Mode             PlanMode
	ID               int
	GameErogsID      int
	PlannedStartDate *time.Time
	PlannedEndDate   *time.Time
	SortOrder        int
	Note             string
}

// PlanResult corresponds to the input at the same slice index.
// For create, ID is the newly generated database ID.
type PlanResult struct {
	Mode PlanMode
	ID   int
}

func ApplyPlanChanges(database *gorm.DB, userID int, inputs []PlanInput) ([]PlanResult, error) {
	if err := validateChanges(userID, inputs); err != nil {
		return nil, err
	}
	results := make([]PlanResult, 0, len(inputs))
	if len(inputs) == 0 {
		return results, nil
	}
	err := database.Transaction(func(tx *gorm.DB) error {
		for _, input := range inputs {
			result := PlanResult{Mode: input.Mode, ID: input.ID}
			switch input.Mode {
			case PlanModeCreate:
				created, err := db.CreateUserGamePlan(tx, makePlan(userID, input))
				if err != nil {
					return err
				}
				result.ID = created.ID
			case PlanModeUpdate:
				if err := db.UpdateUserGamePlan(tx, userID, input.ID, makePlan(userID, input)); err != nil {
					return err
				}
			case PlanModeDelete:
				if err := db.DeleteUserGamePlan(tx, userID, input.ID); err != nil {
					return err
				}
			}
			results = append(results, result)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func validateChanges(userID int, inputs []PlanInput) error {
	if userID <= 0 {
		return db.ErrParameterNotFound
	}
	seen := make(map[int]bool, len(inputs))
	for _, input := range inputs {
		switch input.Mode {
		case PlanModeCreate:
			if input.ID != 0 {
				return ErrInvalidUserGamePlan
			}
		case PlanModeUpdate, PlanModeDelete:
			if input.ID > 0 && seen[input.ID] {
				return ErrInvalidUserGamePlan
			}
			seen[input.ID] = true
		default:
			return ErrInvalidUserGamePlan
		}
	}
	return nil
}

func makePlan(userID int, input PlanInput) db.UserGamePlan {
	plan := db.UserGamePlan{
		ID:               input.ID,
		UserID:           userID,
		PlannedStartDate: input.PlannedStartDate,
		PlannedEndDate:   input.PlannedEndDate,
		SortOrder:        input.SortOrder,
		Note:             input.Note,
	}
	if input.Mode == PlanModeCreate {
		plan.GameErogsID = input.GameErogsID
	}
	return plan
}

package db

import (
	"errors"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
)

var ErrInvalidUserGamePlan = errors.New("kurohelperdb: 預定日期、順序或備註不合法")

type UserGamePlan struct {
	ID               int        `gorm:"primaryKey" json:"id"`
	UserID           int        `json:"userId"`
	GameErogsID      int        `json:"gameErogsId"`
	PlannedStartDate *time.Time `gorm:"type:date" json:"plannedStartDate"`
	PlannedEndDate   *time.Time `gorm:"type:date" json:"plannedEndDate"`
	SortOrder        int        `json:"sortOrder"`
	Note             string     `gorm:"type:text" json:"note"`
	CreatedAt        time.Time  `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt        time.Time  `gorm:"autoUpdateTime" json:"updatedAt"`

	User      *User      `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	GameErogs *GameErogs `gorm:"foreignKey:GameErogsID;references:ID" json:"gameErogs,omitempty"`
}

func CreateUserGamePlan(db *gorm.DB, plan UserGamePlan) (UserGamePlan, error) {
	if plan.UserID <= 0 || plan.GameErogsID <= 0 {
		return UserGamePlan{}, ErrParameterNotFound
	}
	if err := validateUserGamePlanFields(plan); err != nil {
		return UserGamePlan{}, err
	}
	item := UserGamePlan{
		UserID:           plan.UserID,
		GameErogsID:      plan.GameErogsID,
		PlannedStartDate: planDate(plan.PlannedStartDate),
		PlannedEndDate:   planDate(plan.PlannedEndDate),
		SortOrder:        plan.SortOrder,
		Note:             plan.Note,
	}
	err := db.Create(&item).Error
	return item, err
}

func GetUserGamePlansByUserID(db *gorm.DB, userID int) ([]UserGamePlan, error) {
	if userID <= 0 {
		return nil, ErrParameterNotFound
	}
	list := make([]UserGamePlan, 0)
	err := db.Where("user_id = ?", userID).
		Preload("GameErogs", withGamesFallbackImage).Preload("GameErogs.BrandErogs").
		Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

func GetUserGamePlanByID(db *gorm.DB, userID, id int) (UserGamePlan, error) {
	var plan UserGamePlan
	if userID <= 0 || id <= 0 {
		return plan, ErrParameterNotFound
	}
	err := db.Where("user_id = ? AND id = ?", userID, id).
		Preload("GameErogs", withGamesFallbackImage).Preload("GameErogs.BrandErogs").First(&plan).Error
	return plan, err
}

// UpdateUserGamePlan writes editable fields, including zero values and nil dates.
func UpdateUserGamePlan(db *gorm.DB, userID, id int, update UserGamePlan) error {
	if userID <= 0 || id <= 0 {
		return ErrParameterNotFound
	}
	if err := validateUserGamePlanFields(update); err != nil {
		return err
	}
	result := db.Model(&UserGamePlan{}).Where("user_id = ? AND id = ?", userID, id).
		Updates(map[string]any{
			"planned_start_date": planDate(update.PlannedStartDate),
			"planned_end_date":   planDate(update.PlannedEndDate),
			"sort_order":         update.SortOrder,
			"note":               update.Note,
			"updated_at":         time.Now(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateUserGamePlanSortOrder updates only one plan's position.
func UpdateUserGamePlanSortOrder(db *gorm.DB, userID, id, sortOrder int) error {
	if userID <= 0 || id <= 0 {
		return ErrParameterNotFound
	}
	if sortOrder < 0 {
		return ErrInvalidUserGamePlan
	}
	result := db.Model(&UserGamePlan{}).Where("user_id = ? AND id = ?", userID, id).
		Updates(map[string]any{"sort_order": sortOrder, "updated_at": time.Now()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func DeleteUserGamePlan(db *gorm.DB, userID, id int) error {
	if userID <= 0 || id <= 0 {
		return ErrParameterNotFound
	}
	result := db.Where("user_id = ? AND id = ?", userID, id).Delete(&UserGamePlan{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func validateUserGamePlanFields(plan UserGamePlan) error {
	if plan.SortOrder < 0 || !utf8.ValidString(plan.Note) || utf8.RuneCountInString(plan.Note) > 500 {
		return ErrInvalidUserGamePlan
	}
	start, end := planDate(plan.PlannedStartDate), planDate(plan.PlannedEndDate)
	if start != nil && end != nil && start.After(*end) {
		return ErrInvalidUserGamePlan
	}
	return nil
}

// planDate preserves the calendar date without retaining time or timezone.
func planDate(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	y, m, d := value.Date()
	date := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return &date
}

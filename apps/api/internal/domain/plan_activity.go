package domain

import (
	"database/sql"
	"time"
)

type PlanActivityCategory string

const (
	PlanActivityCategoryTransport     PlanActivityCategory = "transport"
	PlanActivityCategorySightseeing   PlanActivityCategory = "sightseeing"
	PlanActivityCategoryMeal          PlanActivityCategory = "meal"
	PlanActivityCategoryAccommodation PlanActivityCategory = "accommodation"
	PlanActivityCategoryActivity      PlanActivityCategory = "activity"
	PlanActivityCategoryShopping      PlanActivityCategory = "shopping"
	PlanActivityCategoryOther         PlanActivityCategory = "other"
)

type PlanActivity struct {
	ID            uint64
	PlanID        uint64
	Date          time.Time
	StartTime     sql.NullString
	EndTime       sql.NullString
	Title         string
	Description   sql.NullString
	Location      sql.NullString
	Category      PlanActivityCategory
	SortOrder     int32
	EstimatedCost sql.NullInt32
	Memo          sql.NullString
	CreatedBy     uint64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

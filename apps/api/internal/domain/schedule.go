package domain

import (
	"database/sql"
	"time"
)

type ScheduleItemType string

const (
	ScheduleItemTypeTransport     ScheduleItemType = "transport"
	ScheduleItemTypeAccommodation ScheduleItemType = "accommodation"
	ScheduleItemTypeActivity      ScheduleItemType = "activity"
	ScheduleItemTypeMeal          ScheduleItemType = "meal"
	ScheduleItemTypeOther         ScheduleItemType = "other"
)

type ScheduleItem struct {
	ID          uint64           `db:"id"`
	GroupID     uint64           `db:"group_id"`
	Title       string           `db:"title"`
	Description sql.NullString   `db:"description"`
	Location    sql.NullString   `db:"location"`
	StartTime   time.Time        `db:"start_time"`
	EndTime     sql.NullTime     `db:"end_time"`
	Type        ScheduleItemType `db:"type"`
	CreatedBy   uint64           `db:"created_by"`
	CreatedAt   time.Time        `db:"created_at"`
}

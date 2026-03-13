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
	ID          uint64
	GroupID     uint64
	Title       string
	Description sql.NullString
	Location    sql.NullString
	StartTime   time.Time
	EndTime     sql.NullTime
	Type        ScheduleItemType
	CreatedBy   uint64
	CreatedAt   time.Time
}

package domain

import (
	"database/sql"
	"time"
)

type Visibility string

const (
	VisibilityPublic  Visibility = "public"
	VisibilityPrivate Visibility = "private"
	VisibilityLimited Visibility = "limited"
)

type Plan struct {
	ID          uint64
	Title       string
	Description sql.NullString
	Destination sql.NullString
	StartDate   sql.NullTime
	EndDate     sql.NullTime
	Budget      sql.NullInt32
	Visibility  Visibility
	OwnerID     uint64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Owner       *User
}

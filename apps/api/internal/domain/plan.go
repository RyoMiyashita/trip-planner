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
	ID          uint64         `db:"id"`
	Title       string         `db:"title"`
	Description sql.NullString `db:"description"`
	Destination sql.NullString `db:"destination"`
	StartDate   sql.NullTime   `db:"start_date"`
	EndDate     sql.NullTime   `db:"end_date"`
	Budget      sql.NullInt32  `db:"budget"`
	Visibility  Visibility     `db:"visibility"`
	OwnerID     uint64         `db:"owner_id"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at"`
	Owner       *User          `db:"-"`
}

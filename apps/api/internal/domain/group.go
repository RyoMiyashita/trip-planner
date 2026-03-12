package domain

import (
	"database/sql"
	"time"
)

type MemberRole string

const (
	MemberRoleOwner  MemberRole = "owner"
	MemberRoleMember MemberRole = "member"
)

type Group struct {
	ID          uint64         `db:"id"`
	Name        string         `db:"name"`
	Description sql.NullString `db:"description"`
	PlanID      sql.NullInt64  `db:"plan_id"`
	OwnerID     uint64         `db:"owner_id"`
	CreatedAt   time.Time      `db:"created_at"`
	Plan        *Plan          `db:"-"`
	Members     []GroupMember  `db:"-"`
}

type GroupMember struct {
	GroupID  uint64     `db:"group_id"`
	UserID   uint64     `db:"user_id"`
	Role     MemberRole `db:"role"`
	JoinedAt time.Time  `db:"joined_at"`
	User     *User      `db:"-"`
}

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
	ID          uint64
	Name        string
	Description sql.NullString
	PlanID      sql.NullInt64
	OwnerID     uint64
	CreatedAt   time.Time
	Plan        *Plan
	Members     []GroupMember
}

type GroupMember struct {
	GroupID  uint64
	UserID   uint64
	Role     MemberRole
	JoinedAt time.Time
	User     *User
}

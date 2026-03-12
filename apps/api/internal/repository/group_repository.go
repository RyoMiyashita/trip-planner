package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type GroupRepository struct {
	db *sqlx.DB
}

func NewGroupRepository(db *sqlx.DB) *GroupRepository {
	return &GroupRepository{db: db}
}

func (r *GroupRepository) Create(ctx context.Context, group *domain.Group) error {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO trip_groups (name, description, plan_id, owner_id) VALUES (?, ?, ?, ?)`,
		group.Name, group.Description, group.PlanID, group.OwnerID,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	group.ID = uint64(id)
	return nil
}

func (r *GroupRepository) FindByID(ctx context.Context, id uint64) (*domain.Group, error) {
	var group domain.Group
	err := r.db.GetContext(ctx, &group, "SELECT * FROM trip_groups WHERE id = ?", id)
	if err != nil {
		return nil, err
	}

	members, err := r.loadMembers(ctx, group.ID)
	if err != nil {
		return nil, err
	}
	group.Members = members

	if group.PlanID.Valid {
		var plan domain.Plan
		err := r.db.GetContext(ctx, &plan, "SELECT * FROM plans WHERE id = ?", group.PlanID.Int64)
		if err == nil {
			group.Plan = &plan
		}
	}

	return &group, nil
}

func (r *GroupRepository) FindByMemberUserID(ctx context.Context, userID uint64) ([]*domain.Group, error) {
	var groups []*domain.Group
	err := r.db.SelectContext(ctx, &groups,
		`SELECT g.* FROM trip_groups g
		 INNER JOIN group_members gm ON g.id = gm.group_id
		 WHERE gm.user_id = ?
		 ORDER BY g.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}

	for _, g := range groups {
		members, err := r.loadMembers(ctx, g.ID)
		if err != nil {
			return nil, err
		}
		g.Members = members

		if g.PlanID.Valid {
			var plan domain.Plan
			err := r.db.GetContext(ctx, &plan, "SELECT * FROM plans WHERE id = ?", g.PlanID.Int64)
			if err == nil {
				g.Plan = &plan
			}
		}
	}

	return groups, nil
}

func (r *GroupRepository) AddMember(ctx context.Context, groupID, userID uint64, role domain.MemberRole) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO group_members (group_id, user_id, role) VALUES (?, ?, ?)",
		groupID, userID, role,
	)
	return err
}

func (r *GroupRepository) RemoveMember(ctx context.Context, groupID, userID uint64) error {
	result, err := r.db.ExecContext(ctx,
		"DELETE FROM group_members WHERE group_id = ? AND user_id = ?",
		groupID, userID,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("member not found")
	}
	return nil
}

func (r *GroupRepository) IsMember(ctx context.Context, groupID, userID uint64) (bool, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ?",
		groupID, userID,
	)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GroupRepository) FindMemberByGroupAndUser(ctx context.Context, groupID, userID uint64) (*domain.GroupMember, error) {
	var member domain.GroupMember
	err := r.db.GetContext(ctx, &member,
		"SELECT * FROM group_members WHERE group_id = ? AND user_id = ?",
		groupID, userID,
	)
	if err != nil {
		return nil, err
	}

	var user domain.User
	err = r.db.GetContext(ctx, &user, "SELECT * FROM users WHERE id = ?", member.UserID)
	if err != nil {
		return nil, err
	}
	member.User = &user

	return &member, nil
}

func (r *GroupRepository) loadMembers(ctx context.Context, groupID uint64) ([]domain.GroupMember, error) {
	var members []domain.GroupMember
	err := r.db.SelectContext(ctx, &members,
		"SELECT * FROM group_members WHERE group_id = ?",
		groupID,
	)
	if err != nil {
		return nil, err
	}

	for i := range members {
		var user domain.User
		err := r.db.GetContext(ctx, &user, "SELECT * FROM users WHERE id = ?", members[i].UserID)
		if err != nil {
			return nil, err
		}
		members[i].User = &user
	}

	return members, nil
}

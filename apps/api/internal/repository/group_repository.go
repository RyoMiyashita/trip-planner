package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/miyazi/trip-planner/apps/api/internal/dbgen"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type GroupRepository struct {
	q *dbgen.Queries
}

func NewGroupRepository(db *sql.DB) *GroupRepository {
	return &GroupRepository{q: dbgen.New(db)}
}

func (r *GroupRepository) Create(ctx context.Context, group *domain.Group) error {
	result, err := r.q.CreateGroup(ctx, dbgen.CreateGroupParams{
		Name:        group.Name,
		Description: group.Description,
		PlanID:      group.PlanID,
		OwnerID:     group.OwnerID,
	})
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
	row, err := r.q.GetGroupByID(ctx, id)
	if err != nil {
		return nil, err
	}
	group := groupToDomain(row)

	members, err := r.loadMembers(ctx, group.ID)
	if err != nil {
		return nil, err
	}
	group.Members = members

	if group.PlanID.Valid {
		plan, err := r.q.GetPlanByID(ctx, uint64(group.PlanID.Int64))
		if err == nil {
			dp := planToDomain(plan)
			group.Plan = dp
		}
	}

	return group, nil
}

func (r *GroupRepository) FindByMemberUserID(ctx context.Context, userID uint64) ([]*domain.Group, error) {
	rows, err := r.q.ListGroupsByMemberUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	groups := make([]*domain.Group, 0, len(rows))
	for _, row := range rows {
		g := groupToDomain(row)

		members, err := r.loadMembers(ctx, g.ID)
		if err != nil {
			return nil, err
		}
		g.Members = members

		if g.PlanID.Valid {
			plan, err := r.q.GetPlanByID(ctx, uint64(g.PlanID.Int64))
			if err == nil {
				dp := planToDomain(plan)
				g.Plan = dp
			}
		}

		groups = append(groups, g)
	}

	return groups, nil
}

func (r *GroupRepository) AddMember(ctx context.Context, groupID, userID uint64, role domain.MemberRole) error {
	return r.q.AddGroupMember(ctx, dbgen.AddGroupMemberParams{
		GroupID: groupID,
		UserID:  userID,
		Role:    dbgen.GroupMembersRole(role),
	})
}

func (r *GroupRepository) RemoveMember(ctx context.Context, groupID, userID uint64) error {
	_, err := r.q.GetGroupMember(ctx, dbgen.GetGroupMemberParams{
		GroupID: groupID,
		UserID:  userID,
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("member not found")
		}
		return err
	}
	return r.q.RemoveGroupMember(ctx, dbgen.RemoveGroupMemberParams{
		GroupID: groupID,
		UserID:  userID,
	})
}

func (r *GroupRepository) IsMember(ctx context.Context, groupID, userID uint64) (bool, error) {
	count, err := r.q.IsGroupMember(ctx, dbgen.IsGroupMemberParams{
		GroupID: groupID,
		UserID:  userID,
	})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GroupRepository) FindMemberByGroupAndUser(ctx context.Context, groupID, userID uint64) (*domain.GroupMember, error) {
	row, err := r.q.GetGroupMember(ctx, dbgen.GetGroupMemberParams{
		GroupID: groupID,
		UserID:  userID,
	})
	if err != nil {
		return nil, err
	}

	member := memberToDomain(row)

	u, err := r.q.GetUserByID(ctx, member.UserID)
	if err != nil {
		return nil, err
	}
	member.User = userToDomain(u)

	return member, nil
}

func (r *GroupRepository) loadMembers(ctx context.Context, groupID uint64) ([]domain.GroupMember, error) {
	rows, err := r.q.ListGroupMembers(ctx, groupID)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return []domain.GroupMember{}, nil
	}

	userIDs := make([]uint64, len(rows))
	for i, row := range rows {
		userIDs[i] = row.UserID
	}

	users, err := r.q.ListUsersByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	userMap := make(map[uint64]*domain.User, len(users))
	for _, u := range users {
		userMap[u.ID] = userToDomain(u)
	}

	members := make([]domain.GroupMember, len(rows))
	for i, row := range rows {
		m := memberToDomain(row)
		m.User = userMap[row.UserID]
		members[i] = *m
	}
	return members, nil
}

func groupToDomain(g dbgen.TripGroup) *domain.Group {
	return &domain.Group{
		ID:          g.ID,
		Name:        g.Name,
		Description: g.Description,
		PlanID:      g.PlanID,
		OwnerID:     g.OwnerID,
		CreatedAt:   g.CreatedAt,
	}
}

func memberToDomain(m dbgen.GroupMember) *domain.GroupMember {
	return &domain.GroupMember{
		GroupID:  m.GroupID,
		UserID:   m.UserID,
		Role:     domain.MemberRole(m.Role),
		JoinedAt: m.JoinedAt,
	}
}

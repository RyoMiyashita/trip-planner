package usecase

import (
	"context"
	"database/sql"
	"errors"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/repository"
)

type GroupUsecase struct {
	groupRepo *repository.GroupRepository
	userRepo  *repository.UserRepository
}

func NewGroupUsecase(groupRepo *repository.GroupRepository, userRepo *repository.UserRepository) *GroupUsecase {
	return &GroupUsecase{groupRepo: groupRepo, userRepo: userRepo}
}

func (u *GroupUsecase) Create(ctx context.Context, ownerID uint64, name, description string, planID *uint64) (*domain.Group, error) {
	group := &domain.Group{
		Name:    name,
		OwnerID: ownerID,
	}

	if description != "" {
		group.Description = sql.NullString{String: description, Valid: true}
	}
	if planID != nil {
		group.PlanID = sql.NullInt64{Int64: int64(*planID), Valid: true}
	}

	if err := u.groupRepo.Create(ctx, group); err != nil {
		return nil, err
	}

	if err := u.groupRepo.AddMember(ctx, group.ID, ownerID, domain.MemberRoleOwner); err != nil {
		return nil, err
	}

	return u.groupRepo.FindByID(ctx, group.ID)
}

func (u *GroupUsecase) GetByID(ctx context.Context, id, requestorID uint64) (*domain.Group, error) {
	isMember, err := u.groupRepo.IsMember(ctx, id, requestorID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, ErrForbidden
	}

	group, err := u.groupRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return group, nil
}

func (u *GroupUsecase) GetUserGroups(ctx context.Context, userID uint64) ([]*domain.Group, error) {
	return u.groupRepo.FindByMemberUserID(ctx, userID)
}

func (u *GroupUsecase) InviteMember(ctx context.Context, groupID, ownerID uint64, email string) (*domain.GroupMember, error) {
	member, err := u.groupRepo.FindMemberByGroupAndUser(ctx, groupID, ownerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrForbidden
		}
		return nil, err
	}
	if member.Role != domain.MemberRoleOwner {
		return nil, ErrForbidden
	}

	user, err := u.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	already, err := u.groupRepo.IsMember(ctx, groupID, user.ID)
	if err != nil {
		return nil, err
	}
	if already {
		return nil, errors.New("user is already a member")
	}

	if err := u.groupRepo.AddMember(ctx, groupID, user.ID, domain.MemberRoleMember); err != nil {
		return nil, err
	}

	return u.groupRepo.FindMemberByGroupAndUser(ctx, groupID, user.ID)
}

func (u *GroupUsecase) RemoveMember(ctx context.Context, groupID, ownerID, targetUserID uint64) error {
	member, err := u.groupRepo.FindMemberByGroupAndUser(ctx, groupID, ownerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrForbidden
		}
		return err
	}
	if member.Role != domain.MemberRoleOwner {
		return ErrForbidden
	}

	if ownerID == targetUserID {
		return errors.New("cannot remove yourself as owner")
	}

	return u.groupRepo.RemoveMember(ctx, groupID, targetUserID)
}

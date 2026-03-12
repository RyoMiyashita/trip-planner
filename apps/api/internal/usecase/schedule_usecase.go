package usecase

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/repository"
)

type CreateScheduleInput struct {
	Title       string
	Description string
	Location    string
	StartTime   time.Time
	EndTime     *time.Time
	Type        domain.ScheduleItemType
}

type UpdateScheduleInput struct {
	Title       *string
	Description *string
	Location    *string
	StartTime   *time.Time
	EndTime     *time.Time
	Type        *domain.ScheduleItemType
}

type ScheduleUsecase struct {
	scheduleRepo *repository.ScheduleRepository
	groupRepo    *repository.GroupRepository
}

func NewScheduleUsecase(scheduleRepo *repository.ScheduleRepository, groupRepo *repository.GroupRepository) *ScheduleUsecase {
	return &ScheduleUsecase{scheduleRepo: scheduleRepo, groupRepo: groupRepo}
}

func (u *ScheduleUsecase) GetGroupSchedule(ctx context.Context, groupID, userID uint64) ([]*domain.ScheduleItem, error) {
	isMember, err := u.groupRepo.IsMember(ctx, groupID, userID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, ErrForbidden
	}

	return u.scheduleRepo.FindByGroupID(ctx, groupID)
}

func (u *ScheduleUsecase) Create(ctx context.Context, groupID, userID uint64, req CreateScheduleInput) (*domain.ScheduleItem, error) {
	isMember, err := u.groupRepo.IsMember(ctx, groupID, userID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, ErrForbidden
	}

	item := &domain.ScheduleItem{
		GroupID:   groupID,
		Title:     req.Title,
		StartTime: req.StartTime,
		Type:      req.Type,
		CreatedBy: userID,
	}

	if req.Description != "" {
		item.Description = sql.NullString{String: req.Description, Valid: true}
	}
	if req.Location != "" {
		item.Location = sql.NullString{String: req.Location, Valid: true}
	}
	if req.EndTime != nil {
		item.EndTime = sql.NullTime{Time: *req.EndTime, Valid: true}
	}

	if err := u.scheduleRepo.Create(ctx, item); err != nil {
		return nil, err
	}

	return u.scheduleRepo.FindByID(ctx, item.ID)
}

func (u *ScheduleUsecase) Update(ctx context.Context, itemID, groupID, userID uint64, req UpdateScheduleInput) (*domain.ScheduleItem, error) {
	isMember, err := u.groupRepo.IsMember(ctx, groupID, userID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, ErrForbidden
	}

	item, err := u.scheduleRepo.FindByID(ctx, itemID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if item.GroupID != groupID {
		return nil, ErrNotFound
	}

	if req.Title != nil {
		item.Title = *req.Title
	}
	if req.Description != nil {
		item.Description = sql.NullString{String: *req.Description, Valid: *req.Description != ""}
	}
	if req.Location != nil {
		item.Location = sql.NullString{String: *req.Location, Valid: *req.Location != ""}
	}
	if req.StartTime != nil {
		item.StartTime = *req.StartTime
	}
	if req.EndTime != nil {
		item.EndTime = sql.NullTime{Time: *req.EndTime, Valid: true}
	}
	if req.Type != nil {
		item.Type = *req.Type
	}

	if err := u.scheduleRepo.Update(ctx, item); err != nil {
		return nil, err
	}

	return u.scheduleRepo.FindByID(ctx, item.ID)
}

func (u *ScheduleUsecase) Delete(ctx context.Context, itemID, groupID, userID uint64) error {
	isMember, err := u.groupRepo.IsMember(ctx, groupID, userID)
	if err != nil {
		return err
	}
	if !isMember {
		return ErrForbidden
	}

	item, err := u.scheduleRepo.FindByID(ctx, itemID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if item.GroupID != groupID {
		return ErrNotFound
	}

	return u.scheduleRepo.Delete(ctx, itemID)
}

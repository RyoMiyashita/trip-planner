package usecase

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/repository"
)

type CreatePlanActivityInput struct {
	Date          string
	StartTime     string
	EndTime       string
	Title         string
	Description   string
	Location      string
	Category      domain.PlanActivityCategory
	SortOrder     int32
	EstimatedCost *int
	Memo          string
}

type UpdatePlanActivityInput struct {
	Date          *string
	StartTime     *string
	EndTime       *string
	Title         *string
	Description   *string
	Location      *string
	Category      *domain.PlanActivityCategory
	SortOrder     *int32
	EstimatedCost *int
	Memo          *string
}

type PlanActivityUsecase struct {
	activityRepo *repository.PlanActivityRepository
	planRepo     *repository.PlanRepository
}

func NewPlanActivityUsecase(activityRepo *repository.PlanActivityRepository, planRepo *repository.PlanRepository) *PlanActivityUsecase {
	return &PlanActivityUsecase{activityRepo: activityRepo, planRepo: planRepo}
}

func (u *PlanActivityUsecase) List(ctx context.Context, planID uint64, dateFilter string, requestorID uint64) ([]*domain.PlanActivity, error) {
	plan, err := u.planRepo.FindByID(ctx, planID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if plan.Visibility == domain.VisibilityPrivate && plan.OwnerID != requestorID {
		return nil, ErrNotFound
	}

	if dateFilter != "" {
		d, err := time.Parse("2006-01-02", dateFilter)
		if err != nil {
			return nil, err
		}
		return u.activityRepo.FindByPlanIDAndDate(ctx, planID, d)
	}

	return u.activityRepo.FindByPlanID(ctx, planID)
}

func (u *PlanActivityUsecase) Create(ctx context.Context, planID, userID uint64, req CreatePlanActivityInput) (*domain.PlanActivity, error) {
	plan, err := u.planRepo.FindByID(ctx, planID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if plan.OwnerID != userID {
		return nil, ErrForbidden
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, err
	}

	activity := &domain.PlanActivity{
		PlanID:    planID,
		Date:      date,
		Title:     req.Title,
		Category:  req.Category,
		CreatedBy: userID,
	}

	if activity.Category == "" {
		activity.Category = domain.PlanActivityCategoryActivity
	}

	if req.StartTime != "" {
		activity.StartTime = sql.NullString{String: req.StartTime, Valid: true}
	}
	if req.EndTime != "" {
		activity.EndTime = sql.NullString{String: req.EndTime, Valid: true}
	}
	if req.Description != "" {
		activity.Description = sql.NullString{String: req.Description, Valid: true}
	}
	if req.Location != "" {
		activity.Location = sql.NullString{String: req.Location, Valid: true}
	}
	activity.SortOrder = req.SortOrder
	if req.EstimatedCost != nil {
		activity.EstimatedCost = sql.NullInt32{Int32: int32(*req.EstimatedCost), Valid: true}
	}
	if req.Memo != "" {
		activity.Memo = sql.NullString{String: req.Memo, Valid: true}
	}

	if err := u.activityRepo.Create(ctx, activity); err != nil {
		return nil, err
	}

	return u.activityRepo.FindByID(ctx, activity.ID)
}

func (u *PlanActivityUsecase) Update(ctx context.Context, activityID, planID, userID uint64, req UpdatePlanActivityInput) (*domain.PlanActivity, error) {
	plan, err := u.planRepo.FindByID(ctx, planID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if plan.OwnerID != userID {
		return nil, ErrForbidden
	}

	activity, err := u.activityRepo.FindByID(ctx, activityID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if activity.PlanID != planID {
		return nil, ErrNotFound
	}

	if req.Date != nil {
		d, err := time.Parse("2006-01-02", *req.Date)
		if err != nil {
			return nil, err
		}
		activity.Date = d
	}
	if req.StartTime != nil {
		activity.StartTime = sql.NullString{String: *req.StartTime, Valid: *req.StartTime != ""}
	}
	if req.EndTime != nil {
		activity.EndTime = sql.NullString{String: *req.EndTime, Valid: *req.EndTime != ""}
	}
	if req.Title != nil {
		activity.Title = *req.Title
	}
	if req.Description != nil {
		activity.Description = sql.NullString{String: *req.Description, Valid: *req.Description != ""}
	}
	if req.Location != nil {
		activity.Location = sql.NullString{String: *req.Location, Valid: *req.Location != ""}
	}
	if req.Category != nil {
		activity.Category = *req.Category
	}
	if req.SortOrder != nil {
		activity.SortOrder = *req.SortOrder
	}
	if req.EstimatedCost != nil {
		activity.EstimatedCost = sql.NullInt32{Int32: int32(*req.EstimatedCost), Valid: true}
	}
	if req.Memo != nil {
		activity.Memo = sql.NullString{String: *req.Memo, Valid: *req.Memo != ""}
	}

	if err := u.activityRepo.Update(ctx, activity); err != nil {
		return nil, err
	}

	return u.activityRepo.FindByID(ctx, activity.ID)
}

func (u *PlanActivityUsecase) Delete(ctx context.Context, activityID, planID, userID uint64) error {
	plan, err := u.planRepo.FindByID(ctx, planID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if plan.OwnerID != userID {
		return ErrForbidden
	}

	activity, err := u.activityRepo.FindByID(ctx, activityID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if activity.PlanID != planID {
		return ErrNotFound
	}

	return u.activityRepo.Delete(ctx, activityID)
}

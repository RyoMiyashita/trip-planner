package usecase

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/repository"
)

var ErrForbidden = errors.New("forbidden")

type CreatePlanInput struct {
	Title       string
	Description string
	Destination string
	StartDate   string
	EndDate     string
	Budget      *int
	Visibility  domain.Visibility
}

type UpdatePlanInput struct {
	Title       *string
	Description *string
	Destination *string
	StartDate   *string
	EndDate     *string
	Budget      *int
	Visibility  *domain.Visibility
}

type PlanUsecase struct {
	planRepo *repository.PlanRepository
	userRepo *repository.UserRepository
}

func NewPlanUsecase(planRepo *repository.PlanRepository, userRepo *repository.UserRepository) *PlanUsecase {
	return &PlanUsecase{planRepo: planRepo, userRepo: userRepo}
}

func (u *PlanUsecase) Create(ctx context.Context, ownerID uint64, req CreatePlanInput) (*domain.Plan, error) {
	plan := &domain.Plan{
		Title:      req.Title,
		Visibility: req.Visibility,
		OwnerID:    ownerID,
	}

	if plan.Visibility == "" {
		plan.Visibility = domain.VisibilityPrivate
	}

	if req.Description != "" {
		plan.Description = sql.NullString{String: req.Description, Valid: true}
	}
	if req.Destination != "" {
		plan.Destination = sql.NullString{String: req.Destination, Valid: true}
	}
	if req.StartDate != "" {
		t, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			return nil, err
		}
		plan.StartDate = sql.NullTime{Time: t, Valid: true}
	}
	if req.EndDate != "" {
		t, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			return nil, err
		}
		plan.EndDate = sql.NullTime{Time: t, Valid: true}
	}
	if req.Budget != nil {
		plan.Budget = sql.NullInt32{Int32: int32(*req.Budget), Valid: true}
	}

	if err := u.planRepo.Create(ctx, plan); err != nil {
		return nil, err
	}

	return u.planRepo.FindByID(ctx, plan.ID)
}

func (u *PlanUsecase) GetByID(ctx context.Context, id uint64, requestorID uint64) (*domain.Plan, error) {
	plan, err := u.planRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if plan.Visibility == domain.VisibilityPrivate && plan.OwnerID != requestorID {
		return nil, ErrNotFound
	}

	return plan, nil
}

func (u *PlanUsecase) GetPublicList(ctx context.Context, page, limit int) ([]*domain.Plan, int, error) {
	return u.planRepo.FindAll(ctx, page, limit, string(domain.VisibilityPublic))
}

func (u *PlanUsecase) ListAll(ctx context.Context, page, limit int, visibilityFilter string) ([]*domain.Plan, int, error) {
	return u.planRepo.FindAll(ctx, page, limit, visibilityFilter)
}

func (u *PlanUsecase) Update(ctx context.Context, id, ownerID uint64, req UpdatePlanInput) (*domain.Plan, error) {
	plan, err := u.planRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if plan.OwnerID != ownerID {
		return nil, ErrForbidden
	}

	if req.Title != nil {
		plan.Title = *req.Title
	}
	if req.Description != nil {
		plan.Description = sql.NullString{String: *req.Description, Valid: *req.Description != ""}
	}
	if req.Destination != nil {
		plan.Destination = sql.NullString{String: *req.Destination, Valid: *req.Destination != ""}
	}
	if req.StartDate != nil {
		if *req.StartDate == "" {
			plan.StartDate = sql.NullTime{}
		} else {
			t, err := time.Parse("2006-01-02", *req.StartDate)
			if err != nil {
				return nil, err
			}
			plan.StartDate = sql.NullTime{Time: t, Valid: true}
		}
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			plan.EndDate = sql.NullTime{}
		} else {
			t, err := time.Parse("2006-01-02", *req.EndDate)
			if err != nil {
				return nil, err
			}
			plan.EndDate = sql.NullTime{Time: t, Valid: true}
		}
	}
	if req.Budget != nil {
		plan.Budget = sql.NullInt32{Int32: int32(*req.Budget), Valid: true}
	}
	if req.Visibility != nil {
		plan.Visibility = *req.Visibility
	}

	if err := u.planRepo.Update(ctx, plan); err != nil {
		return nil, err
	}

	return u.planRepo.FindByID(ctx, plan.ID)
}

func (u *PlanUsecase) Delete(ctx context.Context, id, ownerID uint64) error {
	plan, err := u.planRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if plan.OwnerID != ownerID {
		return ErrForbidden
	}

	return u.planRepo.Delete(ctx, id)
}

func (u *PlanUsecase) Clone(ctx context.Context, id, newOwnerID uint64) (*domain.Plan, error) {
	original, err := u.planRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	clone := &domain.Plan{
		Title:       original.Title,
		Description: original.Description,
		Destination: original.Destination,
		StartDate:   original.StartDate,
		EndDate:     original.EndDate,
		Budget:      original.Budget,
		Visibility:  domain.VisibilityPrivate,
		OwnerID:     newOwnerID,
	}

	if err := u.planRepo.Create(ctx, clone); err != nil {
		return nil, err
	}

	return u.planRepo.FindByID(ctx, clone.ID)
}

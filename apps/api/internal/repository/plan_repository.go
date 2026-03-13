package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/miyazi/trip-planner/apps/api/internal/dbgen"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type PlanRepository struct {
	q *dbgen.Queries
}

func NewPlanRepository(db *sql.DB) *PlanRepository {
	return &PlanRepository{q: dbgen.New(db)}
}

func (r *PlanRepository) Create(ctx context.Context, plan *domain.Plan) error {
	result, err := r.q.CreatePlan(ctx, dbgen.CreatePlanParams{
		Title:       plan.Title,
		Description: plan.Description,
		Destination: plan.Destination,
		StartDate:   plan.StartDate,
		EndDate:     plan.EndDate,
		Budget:      plan.Budget,
		Visibility:  dbgen.PlansVisibility(plan.Visibility),
		OwnerID:     plan.OwnerID,
	})
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	plan.ID = uint64(id)
	return nil
}

func (r *PlanRepository) FindByID(ctx context.Context, id uint64) (*domain.Plan, error) {
	row, err := r.q.GetPlanByID(ctx, id)
	if err != nil {
		return nil, err
	}
	owner, err := r.loadOwner(ctx, row.OwnerID)
	if err != nil {
		return nil, err
	}
	p := planToDomain(row)
	p.Owner = owner
	return p, nil
}

func (r *PlanRepository) FindAll(ctx context.Context, page, limit int, visibilityFilter string) ([]*domain.Plan, int, error) {
	offset := (page - 1) * limit

	if visibilityFilter != string(domain.VisibilityPublic) {
		return nil, 0, fmt.Errorf("unsupported visibility filter: %s", visibilityFilter)
	}

	total, err := r.q.CountPublicPlans(ctx)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListPublicPlans(ctx, dbgen.ListPublicPlansParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}

	plans, err := r.plansWithOwners(ctx, rows)
	if err != nil {
		return nil, 0, err
	}

	return plans, int(total), nil
}

func (r *PlanRepository) FindByOwnerID(ctx context.Context, ownerID uint64, page, limit int) ([]*domain.Plan, int, error) {
	offset := (page - 1) * limit

	total, err := r.q.CountPlansByOwner(ctx, ownerID)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListPlansByOwner(ctx, dbgen.ListPlansByOwnerParams{
		OwnerID: ownerID,
		Limit:   int32(limit),
		Offset:  int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}

	plans, err := r.plansWithOwners(ctx, rows)
	if err != nil {
		return nil, 0, err
	}

	return plans, int(total), nil
}

func (r *PlanRepository) Update(ctx context.Context, plan *domain.Plan) error {
	return r.q.UpdatePlan(ctx, dbgen.UpdatePlanParams{
		Title:       plan.Title,
		Description: plan.Description,
		Destination: plan.Destination,
		StartDate:   plan.StartDate,
		EndDate:     plan.EndDate,
		Budget:      plan.Budget,
		Visibility:  dbgen.PlansVisibility(plan.Visibility),
		ID:          plan.ID,
	})
}

func (r *PlanRepository) Delete(ctx context.Context, id uint64) error {
	return r.q.DeletePlan(ctx, id)
}

func (r *PlanRepository) FindByIDWithOwner(ctx context.Context, id uint64) (*domain.Plan, error) {
	return r.FindByID(ctx, id)
}

func (r *PlanRepository) loadOwner(ctx context.Context, ownerID uint64) (*domain.User, error) {
	u, err := r.q.GetUserByID(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	return userToDomain(u), nil
}

func (r *PlanRepository) plansWithOwners(ctx context.Context, rows []dbgen.Plan) ([]*domain.Plan, error) {
	if len(rows) == 0 {
		return []*domain.Plan{}, nil
	}

	ownerIDs := make([]uint64, 0, len(rows))
	seen := make(map[uint64]bool)
	for _, row := range rows {
		if !seen[row.OwnerID] {
			ownerIDs = append(ownerIDs, row.OwnerID)
			seen[row.OwnerID] = true
		}
	}

	users, err := r.q.ListUsersByIDs(ctx, ownerIDs)
	if err != nil {
		return nil, err
	}
	userMap := make(map[uint64]*domain.User, len(users))
	for _, u := range users {
		userMap[u.ID] = userToDomain(u)
	}

	plans := make([]*domain.Plan, 0, len(rows))
	for _, row := range rows {
		p := planToDomain(row)
		p.Owner = userMap[row.OwnerID]
		plans = append(plans, p)
	}
	return plans, nil
}

func planToDomain(p dbgen.Plan) *domain.Plan {
	return &domain.Plan{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Destination: p.Destination,
		StartDate:   p.StartDate,
		EndDate:     p.EndDate,
		Budget:      p.Budget,
		Visibility:  domain.Visibility(p.Visibility),
		OwnerID:     p.OwnerID,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

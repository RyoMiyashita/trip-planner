package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type PlanRepository struct {
	db *sqlx.DB
}

func NewPlanRepository(db *sqlx.DB) *PlanRepository {
	return &PlanRepository{db: db}
}

func (r *PlanRepository) Create(ctx context.Context, plan *domain.Plan) error {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO plans (title, description, destination, start_date, end_date, budget, visibility, owner_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		plan.Title, plan.Description, plan.Destination, plan.StartDate, plan.EndDate,
		plan.Budget, plan.Visibility, plan.OwnerID,
	)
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
	var plan domain.Plan
	err := r.db.GetContext(ctx, &plan, "SELECT * FROM plans WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	owner, err := r.loadOwner(ctx, plan.OwnerID)
	if err != nil {
		return nil, err
	}
	plan.Owner = owner
	return &plan, nil
}

func (r *PlanRepository) FindAll(ctx context.Context, page, limit int, visibilityFilter string) ([]*domain.Plan, int, error) {
	offset := (page - 1) * limit

	var countQuery, selectQuery string
	var args []interface{}

	if visibilityFilter != "" {
		countQuery = "SELECT COUNT(*) FROM plans WHERE visibility = ?"
		selectQuery = "SELECT * FROM plans WHERE visibility = ? ORDER BY created_at DESC LIMIT ? OFFSET ?"
		args = []interface{}{visibilityFilter}
	} else {
		countQuery = "SELECT COUNT(*) FROM plans"
		selectQuery = "SELECT * FROM plans ORDER BY created_at DESC LIMIT ? OFFSET ?"
	}

	var total int
	if visibilityFilter != "" {
		err := r.db.GetContext(ctx, &total, countQuery, visibilityFilter)
		if err != nil {
			return nil, 0, err
		}
	} else {
		err := r.db.GetContext(ctx, &total, countQuery)
		if err != nil {
			return nil, 0, err
		}
	}

	args = append(args, limit, offset)
	var plans []*domain.Plan
	err := r.db.SelectContext(ctx, &plans, selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}

	for _, p := range plans {
		owner, err := r.loadOwner(ctx, p.OwnerID)
		if err != nil {
			return nil, 0, err
		}
		p.Owner = owner
	}

	return plans, total, nil
}

func (r *PlanRepository) FindByOwnerID(ctx context.Context, ownerID uint64, page, limit int) ([]*domain.Plan, int, error) {
	offset := (page - 1) * limit

	var total int
	err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM plans WHERE owner_id = ?", ownerID)
	if err != nil {
		return nil, 0, err
	}

	var plans []*domain.Plan
	err = r.db.SelectContext(ctx, &plans,
		"SELECT * FROM plans WHERE owner_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?",
		ownerID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	for _, p := range plans {
		owner, err := r.loadOwner(ctx, p.OwnerID)
		if err != nil {
			return nil, 0, err
		}
		p.Owner = owner
	}

	return plans, total, nil
}

func (r *PlanRepository) Update(ctx context.Context, plan *domain.Plan) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE plans SET title = ?, description = ?, destination = ?, start_date = ?,
		 end_date = ?, budget = ?, visibility = ? WHERE id = ?`,
		plan.Title, plan.Description, plan.Destination, plan.StartDate,
		plan.EndDate, plan.Budget, plan.Visibility, plan.ID,
	)
	return err
}

func (r *PlanRepository) Delete(ctx context.Context, id uint64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM plans WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("plan not found")
	}
	return nil
}

func (r *PlanRepository) FindByIDWithOwner(ctx context.Context, id uint64) (*domain.Plan, error) {
	return r.FindByID(ctx, id)
}

func (r *PlanRepository) loadOwner(ctx context.Context, ownerID uint64) (*domain.User, error) {
	var user domain.User
	err := r.db.GetContext(ctx, &user, "SELECT * FROM users WHERE id = ?", ownerID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

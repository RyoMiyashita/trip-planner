package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/miyazi/trip-planner/apps/api/internal/dbgen"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type PlanActivityRepository struct {
	q *dbgen.Queries
}

func NewPlanActivityRepository(db *sql.DB) *PlanActivityRepository {
	return &PlanActivityRepository{q: dbgen.New(db)}
}

func (r *PlanActivityRepository) Create(ctx context.Context, a *domain.PlanActivity) error {
	result, err := r.q.CreatePlanActivity(ctx, dbgen.CreatePlanActivityParams{
		PlanID:        a.PlanID,
		Date:          a.Date,
		StartTime:     a.StartTime,
		EndTime:       a.EndTime,
		Title:         a.Title,
		Description:   a.Description,
		Location:      a.Location,
		Category:      dbgen.PlanActivitiesCategory(a.Category),
		SortOrder:     a.SortOrder,
		EstimatedCost: a.EstimatedCost,
		Memo:          a.Memo,
		CreatedBy:     a.CreatedBy,
	})
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	a.ID = uint64(id)
	return nil
}

func (r *PlanActivityRepository) FindByID(ctx context.Context, id uint64) (*domain.PlanActivity, error) {
	row, err := r.q.GetPlanActivityByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return planActivityToDomain(row), nil
}

func (r *PlanActivityRepository) FindByPlanID(ctx context.Context, planID uint64) ([]*domain.PlanActivity, error) {
	rows, err := r.q.ListPlanActivitiesByPlanID(ctx, planID)
	if err != nil {
		return nil, err
	}
	items := make([]*domain.PlanActivity, len(rows))
	for i, row := range rows {
		items[i] = planActivityToDomain(row)
	}
	return items, nil
}

func (r *PlanActivityRepository) FindByPlanIDAndDate(ctx context.Context, planID uint64, date time.Time) ([]*domain.PlanActivity, error) {
	rows, err := r.q.ListPlanActivitiesByPlanIDAndDate(ctx, dbgen.ListPlanActivitiesByPlanIDAndDateParams{
		PlanID: planID,
		Date:   date,
	})
	if err != nil {
		return nil, err
	}
	items := make([]*domain.PlanActivity, len(rows))
	for i, row := range rows {
		items[i] = planActivityToDomain(row)
	}
	return items, nil
}

func (r *PlanActivityRepository) Update(ctx context.Context, a *domain.PlanActivity) error {
	return r.q.UpdatePlanActivity(ctx, dbgen.UpdatePlanActivityParams{
		Date:          a.Date,
		StartTime:     a.StartTime,
		EndTime:       a.EndTime,
		Title:         a.Title,
		Description:   a.Description,
		Location:      a.Location,
		Category:      dbgen.PlanActivitiesCategory(a.Category),
		SortOrder:     a.SortOrder,
		EstimatedCost: a.EstimatedCost,
		Memo:          a.Memo,
		ID:            a.ID,
	})
}

func (r *PlanActivityRepository) Delete(ctx context.Context, id uint64) error {
	return r.q.DeletePlanActivity(ctx, id)
}

func planActivityToDomain(a dbgen.PlanActivity) *domain.PlanActivity {
	return &domain.PlanActivity{
		ID:            a.ID,
		PlanID:        a.PlanID,
		Date:          a.Date,
		StartTime:     a.StartTime,
		EndTime:       a.EndTime,
		Title:         a.Title,
		Description:   a.Description,
		Location:      a.Location,
		Category:      domain.PlanActivityCategory(a.Category),
		SortOrder:     a.SortOrder,
		EstimatedCost: a.EstimatedCost,
		Memo:          a.Memo,
		CreatedBy:     a.CreatedBy,
		CreatedAt:     a.CreatedAt,
		UpdatedAt:     a.UpdatedAt,
	}
}


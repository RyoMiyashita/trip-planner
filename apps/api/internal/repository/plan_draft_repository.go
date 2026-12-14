package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/miyazi/trip-planner/apps/api/internal/dbgen"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

// PlanDraftRepository saves a committed plan draft.
type PlanDraftRepository struct {
	db *sql.DB
}

func NewPlanDraftRepository(db *sql.DB) *PlanDraftRepository {
	return &PlanDraftRepository{db: db}
}

// CreatePlanWithActivities inserts the plan and all of its activities in one
// transaction, so a failure part way leaves nothing behind. On success the
// IDs are set on plan and on each activity.
func (r *PlanDraftRepository) CreatePlanWithActivities(ctx context.Context, plan *domain.Plan, activities []*domain.PlanActivity) (err error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
				err = errors.Join(err, fmt.Errorf("rollback: %w", rbErr))
			}
		}
	}()

	q := dbgen.New(tx)

	result, err := q.CreatePlan(ctx, dbgen.CreatePlanParams{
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
		return fmt.Errorf("create plan: %w", err)
	}
	planID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("create plan: %w", err)
	}

	activityIDs := make([]uint64, len(activities))
	for i, a := range activities {
		result, err := q.CreatePlanActivity(ctx, dbgen.CreatePlanActivityParams{
			PlanID:        uint64(planID),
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
			return fmt.Errorf("create plan activity %d: %w", i, err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("create plan activity %d: %w", i, err)
		}
		activityIDs[i] = uint64(id)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	plan.ID = uint64(planID)
	for i, a := range activities {
		a.PlanID = plan.ID
		a.ID = activityIDs[i]
	}
	return nil
}

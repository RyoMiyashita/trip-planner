package repository

import (
	"context"
	"database/sql"

	"github.com/miyazi/trip-planner/apps/api/internal/dbgen"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type ScheduleRepository struct {
	q *dbgen.Queries
}

func NewScheduleRepository(db *sql.DB) *ScheduleRepository {
	return &ScheduleRepository{q: dbgen.New(db)}
}

func (r *ScheduleRepository) Create(ctx context.Context, item *domain.ScheduleItem) error {
	result, err := r.q.CreateScheduleItem(ctx, dbgen.CreateScheduleItemParams{
		GroupID:     item.GroupID,
		Title:       item.Title,
		Description: item.Description,
		Location:    item.Location,
		StartTime:   item.StartTime,
		EndTime:     item.EndTime,
		Type:        dbgen.ScheduleItemsType(item.Type),
		CreatedBy:   item.CreatedBy,
	})
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	item.ID = uint64(id)
	return nil
}

func (r *ScheduleRepository) FindByGroupID(ctx context.Context, groupID uint64) ([]*domain.ScheduleItem, error) {
	rows, err := r.q.ListScheduleItemsByGroupID(ctx, groupID)
	if err != nil {
		return nil, err
	}

	items := make([]*domain.ScheduleItem, len(rows))
	for i, row := range rows {
		items[i] = scheduleItemToDomain(row)
	}
	return items, nil
}

func (r *ScheduleRepository) FindByID(ctx context.Context, id uint64) (*domain.ScheduleItem, error) {
	row, err := r.q.GetScheduleItemByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return scheduleItemToDomain(row), nil
}

func (r *ScheduleRepository) Update(ctx context.Context, item *domain.ScheduleItem) error {
	return r.q.UpdateScheduleItem(ctx, dbgen.UpdateScheduleItemParams{
		Title:       item.Title,
		Description: item.Description,
		Location:    item.Location,
		StartTime:   item.StartTime,
		EndTime:     item.EndTime,
		Type:        dbgen.ScheduleItemsType(item.Type),
		ID:          item.ID,
	})
}

func (r *ScheduleRepository) Delete(ctx context.Context, id uint64) error {
	return r.q.DeleteScheduleItem(ctx, id)
}

func scheduleItemToDomain(s dbgen.ScheduleItem) *domain.ScheduleItem {
	return &domain.ScheduleItem{
		ID:          s.ID,
		GroupID:     s.GroupID,
		Title:       s.Title,
		Description: s.Description,
		Location:    s.Location,
		StartTime:   s.StartTime,
		EndTime:     s.EndTime,
		Type:        domain.ScheduleItemType(s.Type),
		CreatedBy:   s.CreatedBy,
		CreatedAt:   s.CreatedAt,
	}
}

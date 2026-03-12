package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type ScheduleRepository struct {
	db *sqlx.DB
}

func NewScheduleRepository(db *sqlx.DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Create(ctx context.Context, item *domain.ScheduleItem) error {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO schedule_items (group_id, title, description, location, start_time, end_time, type, created_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		item.GroupID, item.Title, item.Description, item.Location,
		item.StartTime, item.EndTime, item.Type, item.CreatedBy,
	)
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
	var items []*domain.ScheduleItem
	err := r.db.SelectContext(ctx, &items,
		"SELECT * FROM schedule_items WHERE group_id = ? ORDER BY start_time ASC",
		groupID,
	)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *ScheduleRepository) FindByID(ctx context.Context, id uint64) (*domain.ScheduleItem, error) {
	var item domain.ScheduleItem
	err := r.db.GetContext(ctx, &item, "SELECT * FROM schedule_items WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ScheduleRepository) Update(ctx context.Context, item *domain.ScheduleItem) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE schedule_items SET title = ?, description = ?, location = ?,
		 start_time = ?, end_time = ?, type = ? WHERE id = ?`,
		item.Title, item.Description, item.Location,
		item.StartTime, item.EndTime, item.Type, item.ID,
	)
	return err
}

func (r *ScheduleRepository) Delete(ctx context.Context, id uint64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM schedule_items WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("schedule item not found")
	}
	return nil
}

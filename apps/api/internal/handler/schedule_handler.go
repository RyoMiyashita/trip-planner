package handler

import (
	"context"
	"errors"
	"log/slog"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/middleware"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
	"github.com/miyazi/trip-planner/apps/api/internal/usecase"
)

func (h *Handler) CreateScheduleItem(ctx context.Context, req *ogen.CreateScheduleItemRequest, params ogen.CreateScheduleItemParams) (ogen.CreateScheduleItemRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.CreateScheduleItemUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	input := usecase.CreateScheduleInput{
		Title:     req.Title,
		StartTime: req.StartTime,
		Type:      domain.ScheduleItemType(req.Type),
	}
	if v, ok := req.Description.Get(); ok {
		input.Description = v
	}
	if v, ok := req.Location.Get(); ok {
		input.Location = v
	}
	if v, ok := req.EndTime.Get(); ok {
		input.EndTime = &v
	}

	item, err := h.scheduleUsecase.Create(ctx, uint64(params.GroupId), userID, input)
	if err != nil {
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "createScheduleItem: forbidden", "groupID", params.GroupId, "userID", userID)
			return &ogen.CreateScheduleItemUnauthorized{Code: "FORBIDDEN", Message: "not a member"}, nil
		}
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "createScheduleItem: group not found", "groupID", params.GroupId)
			return &ogen.CreateScheduleItemNotFound{Code: "NOT_FOUND", Message: "group not found"}, nil
		}
		slog.ErrorContext(ctx, "createScheduleItem failed", "error", err, "groupID", params.GroupId, "userID", userID)
		return &ogen.CreateScheduleItemBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.ScheduleItemResponse{Item: scheduleItemToOgen(item)}, nil
}

func (h *Handler) ListScheduleItems(ctx context.Context, params ogen.ListScheduleItemsParams) (ogen.ListScheduleItemsRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.ListScheduleItemsUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	items, err := h.scheduleUsecase.GetGroupSchedule(ctx, uint64(params.GroupId), userID)
	if err != nil {
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "listScheduleItems: forbidden", "groupID", params.GroupId, "userID", userID)
			return &ogen.ListScheduleItemsUnauthorized{Code: "FORBIDDEN", Message: "not a member"}, nil
		}
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "listScheduleItems: group not found", "groupID", params.GroupId)
			return &ogen.ListScheduleItemsNotFound{Code: "NOT_FOUND", Message: "group not found"}, nil
		}
		slog.ErrorContext(ctx, "listScheduleItems failed", "error", err, "groupID", params.GroupId)
		return &ogen.ListScheduleItemsNotFound{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	ogenItems := make([]ogen.ScheduleItem, 0, len(items))
	for _, item := range items {
		ogenItems = append(ogenItems, scheduleItemToOgen(item))
	}

	return &ogen.ScheduleItemListResponse{Items: ogenItems}, nil
}

func (h *Handler) UpdateScheduleItem(ctx context.Context, req *ogen.UpdateScheduleItemRequest, params ogen.UpdateScheduleItemParams) (ogen.UpdateScheduleItemRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.UpdateScheduleItemUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	input := usecase.UpdateScheduleInput{}
	if v, ok := req.Title.Get(); ok {
		input.Title = &v
	}
	if v, ok := req.Description.Get(); ok {
		input.Description = &v
	}
	if v, ok := req.Location.Get(); ok {
		input.Location = &v
	}
	if v, ok := req.StartTime.Get(); ok {
		input.StartTime = &v
	}
	if v, ok := req.EndTime.Get(); ok {
		input.EndTime = &v
	}
	if v, ok := req.Type.Get(); ok {
		t := domain.ScheduleItemType(v)
		input.Type = &t
	}

	item, err := h.scheduleUsecase.Update(ctx, uint64(params.ItemId), uint64(params.GroupId), userID, input)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "updateScheduleItem: not found", "itemID", params.ItemId, "groupID", params.GroupId)
			return &ogen.UpdateScheduleItemNotFound{Code: "NOT_FOUND", Message: "schedule item not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "updateScheduleItem: forbidden", "itemID", params.ItemId, "userID", userID)
			return &ogen.UpdateScheduleItemUnauthorized{Code: "FORBIDDEN", Message: "not a member"}, nil
		}
		slog.ErrorContext(ctx, "updateScheduleItem failed", "error", err, "itemID", params.ItemId, "groupID", params.GroupId)
		return &ogen.UpdateScheduleItemBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.ScheduleItemResponse{Item: scheduleItemToOgen(item)}, nil
}

func (h *Handler) DeleteScheduleItem(ctx context.Context, params ogen.DeleteScheduleItemParams) (ogen.DeleteScheduleItemRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.DeleteScheduleItemUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	err := h.scheduleUsecase.Delete(ctx, uint64(params.ItemId), uint64(params.GroupId), userID)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "deleteScheduleItem: not found", "itemID", params.ItemId, "groupID", params.GroupId)
			return &ogen.DeleteScheduleItemNotFound{Code: "NOT_FOUND", Message: "schedule item not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "deleteScheduleItem: forbidden", "itemID", params.ItemId, "userID", userID)
			return &ogen.DeleteScheduleItemUnauthorized{Code: "FORBIDDEN", Message: "not a member"}, nil
		}
		slog.ErrorContext(ctx, "deleteScheduleItem failed", "error", err, "itemID", params.ItemId, "groupID", params.GroupId)
		return &ogen.DeleteScheduleItemNotFound{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	return &ogen.DeleteScheduleItemNoContent{}, nil
}

func scheduleItemToOgen(item *domain.ScheduleItem) ogen.ScheduleItem {
	si := ogen.ScheduleItem{
		ID:        int64(item.ID),
		GroupID:   int64(item.GroupID),
		Title:     item.Title,
		StartTime: item.StartTime,
		Type:      ogen.ScheduleItemType(item.Type),
		CreatedBy: int64(item.CreatedBy),
		CreatedAt: item.CreatedAt,
	}

	if item.Description.Valid {
		si.Description.SetTo(item.Description.String)
	} else {
		si.Description.SetToNull()
	}
	if item.Location.Valid {
		si.Location.SetTo(item.Location.String)
	} else {
		si.Location.SetToNull()
	}
	if item.EndTime.Valid {
		si.EndTime.SetTo(item.EndTime.Time)
	} else {
		si.EndTime.SetToNull()
	}

	return si
}

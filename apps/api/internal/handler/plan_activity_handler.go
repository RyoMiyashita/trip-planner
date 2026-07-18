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

func (h *Handler) ListPlanActivities(ctx context.Context, params ogen.ListPlanActivitiesParams) (ogen.ListPlanActivitiesRes, error) {
	userID, _ := middleware.UserIDFromContext(ctx)

	var dateFilter string
	if v, ok := params.Date.Get(); ok {
		dateFilter = v.Format("2006-01-02")
	}

	activities, err := h.planActivityUsecase.List(ctx, uint64(params.PlanId), dateFilter, userID)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "listPlanActivities: plan not found", "planID", params.PlanId)
			return &ogen.ErrorResponse{Code: "NOT_FOUND", Message: "plan not found"}, nil
		}
		slog.ErrorContext(ctx, "listPlanActivities failed", "error", err, "planID", params.PlanId)
		return &ogen.ErrorResponse{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	ogenActivities := make([]ogen.PlanActivity, 0, len(activities))
	for _, a := range activities {
		ogenActivities = append(ogenActivities, planActivityToOgen(a))
	}

	return &ogen.PlanActivityListResponse{Activities: ogenActivities}, nil
}

func (h *Handler) CreatePlanActivity(ctx context.Context, req *ogen.CreatePlanActivityRequest, params ogen.CreatePlanActivityParams) (ogen.CreatePlanActivityRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.CreatePlanActivityUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	input := usecase.CreatePlanActivityInput{
		Date:  req.Date.Format("2006-01-02"),
		Title: req.Title,
	}
	if v, ok := req.StartTime.Get(); ok {
		input.StartTime = v
	}
	if v, ok := req.EndTime.Get(); ok {
		input.EndTime = v
	}
	if v, ok := req.Description.Get(); ok {
		input.Description = v
	}
	if v, ok := req.Location.Get(); ok {
		input.Location = v
	}
	if v, ok := req.Category.Get(); ok {
		input.Category = domain.PlanActivityCategory(v)
	}
	if v, ok := req.SortOrder.Get(); ok {
		input.SortOrder = int32(v)
	}
	if v, ok := req.EstimatedCost.Get(); ok {
		input.EstimatedCost = &v
	}
	if v, ok := req.Memo.Get(); ok {
		input.Memo = v
	}

	activity, err := h.planActivityUsecase.Create(ctx, uint64(params.PlanId), userID, input)
	if err != nil {
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "createPlanActivity: forbidden", "planID", params.PlanId, "userID", userID)
			return &ogen.CreatePlanActivityUnauthorized{Code: "FORBIDDEN", Message: "not the plan owner"}, nil
		}
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "createPlanActivity: plan not found", "planID", params.PlanId)
			return &ogen.CreatePlanActivityNotFound{Code: "NOT_FOUND", Message: "plan not found"}, nil
		}
		slog.ErrorContext(ctx, "createPlanActivity failed", "error", err, "planID", params.PlanId, "userID", userID)
		return &ogen.CreatePlanActivityBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.PlanActivityResponse{Activity: planActivityToOgen(activity)}, nil
}

func (h *Handler) UpdatePlanActivity(ctx context.Context, req *ogen.UpdatePlanActivityRequest, params ogen.UpdatePlanActivityParams) (ogen.UpdatePlanActivityRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.UpdatePlanActivityUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	input := usecase.UpdatePlanActivityInput{}
	if v, ok := req.Date.Get(); ok {
		s := v.Format("2006-01-02")
		input.Date = &s
	}
	if v, ok := req.StartTime.Get(); ok {
		input.StartTime = &v
	}
	if v, ok := req.EndTime.Get(); ok {
		input.EndTime = &v
	}
	if v, ok := req.Title.Get(); ok {
		input.Title = &v
	}
	if v, ok := req.Description.Get(); ok {
		input.Description = &v
	}
	if v, ok := req.Location.Get(); ok {
		input.Location = &v
	}
	if v, ok := req.Category.Get(); ok {
		c := domain.PlanActivityCategory(v)
		input.Category = &c
	}
	if v, ok := req.SortOrder.Get(); ok {
		s := int32(v)
		input.SortOrder = &s
	}
	if v, ok := req.EstimatedCost.Get(); ok {
		input.EstimatedCost = &v
	}
	if v, ok := req.Memo.Get(); ok {
		input.Memo = &v
	}

	activity, err := h.planActivityUsecase.Update(ctx, uint64(params.ActivityId), uint64(params.PlanId), userID, input)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "updatePlanActivity: not found", "activityID", params.ActivityId, "planID", params.PlanId)
			return &ogen.UpdatePlanActivityNotFound{Code: "NOT_FOUND", Message: "activity not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "updatePlanActivity: forbidden", "planID", params.PlanId, "userID", userID)
			return &ogen.UpdatePlanActivityUnauthorized{Code: "FORBIDDEN", Message: "not the plan owner"}, nil
		}
		slog.ErrorContext(ctx, "updatePlanActivity failed", "error", err, "activityID", params.ActivityId, "planID", params.PlanId)
		return &ogen.UpdatePlanActivityBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.PlanActivityResponse{Activity: planActivityToOgen(activity)}, nil
}

func (h *Handler) DeletePlanActivity(ctx context.Context, params ogen.DeletePlanActivityParams) (ogen.DeletePlanActivityRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.DeletePlanActivityUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	err := h.planActivityUsecase.Delete(ctx, uint64(params.ActivityId), uint64(params.PlanId), userID)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "deletePlanActivity: not found", "activityID", params.ActivityId, "planID", params.PlanId)
			return &ogen.DeletePlanActivityNotFound{Code: "NOT_FOUND", Message: "activity not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "deletePlanActivity: forbidden", "planID", params.PlanId, "userID", userID)
			return &ogen.DeletePlanActivityUnauthorized{Code: "FORBIDDEN", Message: "not the plan owner"}, nil
		}
		slog.ErrorContext(ctx, "deletePlanActivity failed", "error", err, "activityID", params.ActivityId, "planID", params.PlanId)
		return &ogen.DeletePlanActivityNotFound{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	return &ogen.DeletePlanActivityNoContent{}, nil
}

func planActivityToOgen(a *domain.PlanActivity) ogen.PlanActivity {
	pa := ogen.PlanActivity{
		ID:        int64(a.ID),
		PlanID:    int64(a.PlanID),
		Date:      a.Date,
		Title:     a.Title,
		Category:  ogen.PlanActivityCategory(a.Category),
		SortOrder: int(a.SortOrder),
		CreatedBy: int64(a.CreatedBy),
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}

	if a.StartTime.Valid {
		pa.StartTime.SetTo(a.StartTime.String)
	} else {
		pa.StartTime.SetToNull()
	}
	if a.EndTime.Valid {
		pa.EndTime.SetTo(a.EndTime.String)
	} else {
		pa.EndTime.SetToNull()
	}
	if a.Description.Valid {
		pa.Description.SetTo(a.Description.String)
	} else {
		pa.Description.SetToNull()
	}
	if a.Location.Valid {
		pa.Location.SetTo(a.Location.String)
	} else {
		pa.Location.SetToNull()
	}
	if a.EstimatedCost.Valid {
		pa.EstimatedCost.SetTo(int(a.EstimatedCost.Int32))
	} else {
		pa.EstimatedCost.SetToNull()
	}
	if a.Memo.Valid {
		pa.Memo.SetTo(a.Memo.String)
	} else {
		pa.Memo.SetToNull()
	}

	return pa
}

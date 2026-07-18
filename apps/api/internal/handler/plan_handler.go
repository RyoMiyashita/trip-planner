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

func (h *Handler) CreatePlan(ctx context.Context, req *ogen.CreatePlanRequest) (ogen.CreatePlanRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.CreatePlanUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	input := usecase.CreatePlanInput{
		Title: req.Title,
	}
	if v, ok := req.Description.Get(); ok {
		input.Description = v
	}
	if v, ok := req.Destination.Get(); ok {
		input.Destination = v
	}
	if v, ok := req.StartDate.Get(); ok {
		input.StartDate = v.Format("2006-01-02")
	}
	if v, ok := req.EndDate.Get(); ok {
		input.EndDate = v.Format("2006-01-02")
	}
	if v, ok := req.Budget.Get(); ok {
		input.Budget = &v
	}
	if v, ok := req.Visibility.Get(); ok {
		input.Visibility = domain.Visibility(v)
	}

	plan, err := h.planUsecase.Create(ctx, userID, input)
	if err != nil {
		slog.ErrorContext(ctx, "createPlan failed", "error", err, "userID", userID)
		return &ogen.CreatePlanBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.PlanResponse{Plan: planToOgen(plan)}, nil
}

func (h *Handler) GetPlan(ctx context.Context, params ogen.GetPlanParams) (ogen.GetPlanRes, error) {
	var requestorID uint64
	if id, ok := middleware.UserIDFromContext(ctx); ok {
		requestorID = id
	}

	plan, err := h.planUsecase.GetByID(ctx, uint64(params.PlanId), requestorID)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "getPlan: not found", "planID", params.PlanId)
			return &ogen.ErrorResponse{Code: "NOT_FOUND", Message: "plan not found"}, nil
		}
		slog.ErrorContext(ctx, "getPlan failed", "error", err, "planID", params.PlanId)
		return &ogen.ErrorResponse{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	return &ogen.PlanResponse{Plan: planToOgen(plan)}, nil
}

func (h *Handler) ListPlans(ctx context.Context, params ogen.ListPlansParams) (*ogen.PlanListResponse, error) {
	page := 1
	if v, ok := params.Page.Get(); ok {
		page = v
	}
	limit := 20
	if v, ok := params.Limit.Get(); ok {
		limit = v
	}

	var visibilityFilter string
	if v, ok := params.Visibility.Get(); ok {
		visibilityFilter = string(v)
	}

	plans, total, err := h.planUsecase.ListAll(ctx, page, limit, visibilityFilter)
	if err != nil {
		slog.ErrorContext(ctx, "listPlans failed", "error", err)
		return nil, err
	}

	ogenPlans := make([]ogen.Plan, 0, len(plans))
	for _, p := range plans {
		ogenPlans = append(ogenPlans, planToOgen(p))
	}

	return &ogen.PlanListResponse{
		Plans: ogenPlans,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (h *Handler) UpdatePlan(ctx context.Context, req *ogen.UpdatePlanRequest, params ogen.UpdatePlanParams) (ogen.UpdatePlanRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.UpdatePlanUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	input := usecase.UpdatePlanInput{}
	if v, ok := req.Title.Get(); ok {
		input.Title = &v
	}
	if v, ok := req.Description.Get(); ok {
		input.Description = &v
	}
	if v, ok := req.Destination.Get(); ok {
		input.Destination = &v
	}
	if v, ok := req.StartDate.Get(); ok {
		s := v.Format("2006-01-02")
		input.StartDate = &s
	}
	if v, ok := req.EndDate.Get(); ok {
		s := v.Format("2006-01-02")
		input.EndDate = &s
	}
	if v, ok := req.Budget.Get(); ok {
		input.Budget = &v
	}
	if v, ok := req.Visibility.Get(); ok {
		vis := domain.Visibility(v)
		input.Visibility = &vis
	}

	plan, err := h.planUsecase.Update(ctx, uint64(params.PlanId), userID, input)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "updatePlan: not found", "planID", params.PlanId)
			return &ogen.UpdatePlanNotFound{Code: "NOT_FOUND", Message: "plan not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "updatePlan: forbidden", "planID", params.PlanId, "userID", userID)
			return &ogen.UpdatePlanUnauthorized{Code: "FORBIDDEN", Message: "not the owner"}, nil
		}
		slog.ErrorContext(ctx, "updatePlan failed", "error", err, "planID", params.PlanId, "userID", userID)
		return &ogen.UpdatePlanBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.PlanResponse{Plan: planToOgen(plan)}, nil
}

func (h *Handler) DeletePlan(ctx context.Context, params ogen.DeletePlanParams) (ogen.DeletePlanRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.DeletePlanUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	err := h.planUsecase.Delete(ctx, uint64(params.PlanId), userID)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "deletePlan: not found", "planID", params.PlanId)
			return &ogen.DeletePlanNotFound{Code: "NOT_FOUND", Message: "plan not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "deletePlan: forbidden", "planID", params.PlanId, "userID", userID)
			return &ogen.DeletePlanUnauthorized{Code: "FORBIDDEN", Message: "not the owner"}, nil
		}
		slog.ErrorContext(ctx, "deletePlan failed", "error", err, "planID", params.PlanId, "userID", userID)
		return &ogen.DeletePlanUnauthorized{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	return &ogen.DeletePlanNoContent{}, nil
}

func (h *Handler) ClonePlan(ctx context.Context, params ogen.ClonePlanParams) (ogen.ClonePlanRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.ClonePlanUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	plan, err := h.planUsecase.Clone(ctx, uint64(params.PlanId), userID)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "clonePlan: not found", "planID", params.PlanId)
			return &ogen.ClonePlanNotFound{Code: "NOT_FOUND", Message: "plan not found"}, nil
		}
		slog.ErrorContext(ctx, "clonePlan failed", "error", err, "planID", params.PlanId, "userID", userID)
		return &ogen.ClonePlanNotFound{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	return &ogen.PlanResponse{Plan: planToOgen(plan)}, nil
}

func planToOgen(p *domain.Plan) ogen.Plan {
	plan := ogen.Plan{
		ID:         int64(p.ID),
		Title:      p.Title,
		Visibility: ogen.PlanVisibility(p.Visibility),
		OwnerID:    int64(p.OwnerID),
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}

	if p.Description.Valid {
		plan.Description.SetTo(p.Description.String)
	} else {
		plan.Description.SetToNull()
	}
	if p.Destination.Valid {
		plan.Destination.SetTo(p.Destination.String)
	} else {
		plan.Destination.SetToNull()
	}
	if p.StartDate.Valid {
		plan.StartDate.SetTo(p.StartDate.Time)
	} else {
		plan.StartDate.SetToNull()
	}
	if p.EndDate.Valid {
		plan.EndDate.SetTo(p.EndDate.Time)
	} else {
		plan.EndDate.SetToNull()
	}
	if p.Budget.Valid {
		plan.Budget.SetTo(int(p.Budget.Int32))
	} else {
		plan.Budget.SetToNull()
	}

	if p.Owner != nil {
		plan.Owner = userToResponse(p.Owner)
	}

	return plan
}

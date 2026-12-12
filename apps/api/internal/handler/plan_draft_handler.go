package handler

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/middleware"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
	"github.com/miyazi/trip-planner/apps/api/internal/usecase"
)

const planDraftDateLayout = "2006-01-02"

func (h *Handler) ChatPlanDraft(ctx context.Context, req *ogen.PlanDraftChatRequest) (ogen.ChatPlanDraftRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.ChatPlanDraftUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	input := usecase.PlanDraftChatInput{
		Messages: make([]usecase.PlanDraftChatMessage, 0, len(req.Messages)),
	}
	for _, m := range req.Messages {
		input.Messages = append(input.Messages, usecase.PlanDraftChatMessage{
			Role:    usecase.PlanDraftChatRole(m.Role),
			Content: m.Content,
		})
	}
	if d, ok := req.Draft.Get(); ok {
		draft := planDraftFromOgen(d)
		input.Draft = &draft
	}

	out, err := h.planDraftUsecase.Chat(ctx, userID, input)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidInput):
			return &ogen.ChatPlanDraftBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
		case errors.Is(err, usecase.ErrRateLimited):
			slog.WarnContext(ctx, "chatPlanDraft: rate limited", "userID", userID)
			return &ogen.ChatPlanDraftTooManyRequests{Code: "RATE_LIMITED", Message: "daily AI request limit reached"}, nil
		case errors.Is(err, usecase.ErrAIUnavailable):
			// The cause can hold upstream details, so it is logged, not returned.
			slog.ErrorContext(ctx, "chatPlanDraft: ai unavailable", "error", err, "userID", userID)
			return &ogen.ChatPlanDraftServiceUnavailable{Code: "AI_UNAVAILABLE", Message: "AI is unavailable right now"}, nil
		}
		slog.ErrorContext(ctx, "chatPlanDraft failed", "error", err, "userID", userID)
		return nil, err
	}

	res := &ogen.PlanDraftChatResponse{Reply: out.Reply}
	if out.Draft != nil {
		res.Draft = ogen.NewOptPlanDraft(planDraftToOgen(*out.Draft))
	}
	return res, nil
}

func (h *Handler) CommitPlanDraft(ctx context.Context, req *ogen.CommitPlanDraftRequest) (ogen.CommitPlanDraftRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.CommitPlanDraftUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	input := usecase.CommitPlanDraftInput{Draft: planDraftFromOgen(req.Draft)}
	if v, ok := req.Visibility.Get(); ok {
		input.Visibility = domain.Visibility(v)
	}

	plan, err := h.planDraftUsecase.Commit(ctx, userID, input)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidInput) {
			return &ogen.CommitPlanDraftBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
		}
		slog.ErrorContext(ctx, "commitPlanDraft failed", "error", err, "userID", userID)
		return nil, err
	}

	return &ogen.PlanResponse{Plan: planToOgen(plan)}, nil
}

func planDraftFromOgen(d ogen.PlanDraft) domain.PlanDraft {
	draft := domain.PlanDraft{
		Title:       d.Title,
		Description: d.Description.Or(""),
		Destination: d.Destination.Or(""),
		Activities:  make([]domain.PlanDraftActivity, 0, len(d.Activities)),
	}
	if v, ok := d.StartDate.Get(); ok {
		draft.StartDate = v.Format(planDraftDateLayout)
	}
	if v, ok := d.EndDate.Get(); ok {
		draft.EndDate = v.Format(planDraftDateLayout)
	}
	if v, ok := d.Budget.Get(); ok {
		draft.Budget = &v
	}
	for _, a := range d.Activities {
		activity := domain.PlanDraftActivity{
			Day:         a.Day,
			StartTime:   a.StartTime.Or(""),
			EndTime:     a.EndTime.Or(""),
			Title:       a.Title,
			Description: a.Description.Or(""),
			Location:    a.Location.Or(""),
			Category:    domain.PlanActivityCategory(a.Category),
			Memo:        a.Memo.Or(""),
		}
		if v, ok := a.EstimatedCost.Get(); ok {
			activity.EstimatedCost = &v
		}
		draft.Activities = append(draft.Activities, activity)
	}
	return draft
}

// planDraftToOgen converts a normalized draft. Empty strings become absent
// fields so the client sees one representation of "not set".
func planDraftToOgen(d domain.PlanDraft) ogen.PlanDraft {
	draft := ogen.PlanDraft{
		Title:       d.Title,
		Description: optString(d.Description),
		Destination: optString(d.Destination),
		StartDate:   optDate(d.StartDate),
		EndDate:     optDate(d.EndDate),
		Activities:  make([]ogen.PlanDraftActivity, 0, len(d.Activities)),
	}
	if d.Budget != nil {
		draft.Budget = ogen.NewOptInt(*d.Budget)
	}
	for _, a := range d.Activities {
		activity := ogen.PlanDraftActivity{
			Day:         a.Day,
			StartTime:   optString(a.StartTime),
			EndTime:     optString(a.EndTime),
			Title:       a.Title,
			Description: optString(a.Description),
			Location:    optString(a.Location),
			Category:    ogen.PlanDraftActivityCategory(a.Category),
			Memo:        optString(a.Memo),
		}
		if a.EstimatedCost != nil {
			activity.EstimatedCost = ogen.NewOptInt(*a.EstimatedCost)
		}
		draft.Activities = append(draft.Activities, activity)
	}
	return draft
}

func optString(s string) ogen.OptString {
	if s == "" {
		return ogen.OptString{}
	}
	return ogen.NewOptString(s)
}

func optDate(s string) ogen.OptDate {
	if s == "" {
		return ogen.OptDate{}
	}
	t, err := time.Parse(planDraftDateLayout, s)
	if err != nil {
		return ogen.OptDate{}
	}
	return ogen.NewOptDate(t)
}

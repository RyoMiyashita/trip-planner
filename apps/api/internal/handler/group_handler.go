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

func (h *Handler) CreateGroup(ctx context.Context, req *ogen.CreateGroupRequest) (ogen.CreateGroupRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.CreateGroupUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	var planID *uint64
	if v, ok := req.PlanID.Get(); ok {
		u := uint64(v)
		planID = &u
	}

	var description string
	if v, ok := req.Description.Get(); ok {
		description = v
	}

	group, err := h.groupUsecase.Create(ctx, userID, req.Name, description, planID)
	if err != nil {
		slog.ErrorContext(ctx, "createGroup failed", "error", err, "userID", userID)
		return &ogen.CreateGroupBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.GroupResponse{Group: groupToOgen(group)}, nil
}

func (h *Handler) GetGroup(ctx context.Context, params ogen.GetGroupParams) (ogen.GetGroupRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.GetGroupUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	group, err := h.groupUsecase.GetByID(ctx, uint64(params.GroupId), userID)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "getGroup: not found", "groupID", params.GroupId)
			return &ogen.GetGroupNotFound{Code: "NOT_FOUND", Message: "group not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "getGroup: forbidden", "groupID", params.GroupId, "userID", userID)
			return &ogen.GetGroupUnauthorized{Code: "FORBIDDEN", Message: "not a member"}, nil
		}
		slog.ErrorContext(ctx, "getGroup failed", "error", err, "groupID", params.GroupId)
		return &ogen.GetGroupNotFound{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	return &ogen.GroupResponse{Group: groupToOgen(group)}, nil
}

func (h *Handler) ListGroups(ctx context.Context) (ogen.ListGroupsRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.ErrorResponse{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	groups, err := h.groupUsecase.GetUserGroups(ctx, userID)
	if err != nil {
		slog.ErrorContext(ctx, "listGroups failed", "error", err, "userID", userID)
		return &ogen.ErrorResponse{Code: "INTERNAL_ERROR", Message: err.Error()}, nil
	}

	ogenGroups := make([]ogen.Group, 0, len(groups))
	for _, g := range groups {
		ogenGroups = append(ogenGroups, groupToOgen(g))
	}

	return &ogen.GroupListResponse{Groups: ogenGroups}, nil
}

func (h *Handler) InviteMember(ctx context.Context, req *ogen.InviteMemberRequest, params ogen.InviteMemberParams) (ogen.InviteMemberRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.InviteMemberUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	member, err := h.groupUsecase.InviteMember(ctx, uint64(params.GroupId), userID, req.Email)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "inviteMember: user not found", "email", req.Email, "groupID", params.GroupId)
			return &ogen.InviteMemberNotFound{Code: "NOT_FOUND", Message: "user not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "inviteMember: forbidden", "groupID", params.GroupId, "userID", userID)
			return &ogen.InviteMemberUnauthorized{Code: "FORBIDDEN", Message: "only owner can invite"}, nil
		}
		slog.ErrorContext(ctx, "inviteMember failed", "error", err, "groupID", params.GroupId)
		return &ogen.InviteMemberBadRequest{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.GroupMemberResponse{Member: memberToOgen(member)}, nil
}

func (h *Handler) RemoveMember(ctx context.Context, params ogen.RemoveMemberParams) (ogen.RemoveMemberRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.RemoveMemberUnauthorized{Code: "UNAUTHORIZED", Message: "unauthorized"}, nil
	}

	err := h.groupUsecase.RemoveMember(ctx, uint64(params.GroupId), userID, uint64(params.UserId))
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "removeMember: not found", "groupID", params.GroupId, "targetUserID", params.UserId)
			return &ogen.RemoveMemberNotFound{Code: "NOT_FOUND", Message: "member not found"}, nil
		}
		if errors.Is(err, usecase.ErrForbidden) {
			slog.WarnContext(ctx, "removeMember: forbidden", "groupID", params.GroupId, "userID", userID)
			return &ogen.RemoveMemberUnauthorized{Code: "FORBIDDEN", Message: "only owner can remove"}, nil
		}
		slog.ErrorContext(ctx, "removeMember failed", "error", err, "groupID", params.GroupId)
		return &ogen.RemoveMemberNotFound{Code: "BAD_REQUEST", Message: err.Error()}, nil
	}

	return &ogen.RemoveMemberNoContent{}, nil
}

func groupToOgen(g *domain.Group) ogen.Group {
	group := ogen.Group{
		ID:      int64(g.ID),
		Name:    g.Name,
		OwnerID: int64(g.OwnerID),
		Members: make([]ogen.GroupMember, 0, len(g.Members)),
	}

	if g.Description.Valid {
		group.Description.SetTo(g.Description.String)
	} else {
		group.Description.SetToNull()
	}

	if g.PlanID.Valid {
		group.PlanID.SetTo(g.PlanID.Int64)
	} else {
		group.PlanID.SetToNull()
	}

	if g.Plan != nil {
		ogenPlan := planToOgen(g.Plan)
		group.Plan.SetTo(ogenPlan)
	} else {
		group.Plan.SetToNull()
	}

	group.CreatedAt = g.CreatedAt

	for _, m := range g.Members {
		group.Members = append(group.Members, memberToOgen(&m))
	}

	return group
}

func memberToOgen(m *domain.GroupMember) ogen.GroupMember {
	member := ogen.GroupMember{
		UserID:   int64(m.UserID),
		Role:     ogen.GroupMemberRole(m.Role),
		JoinedAt: m.JoinedAt,
	}
	if m.User != nil {
		member.User = userToResponse(m.User)
	}
	return member
}

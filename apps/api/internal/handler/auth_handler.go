package handler

import (
	"context"
	"errors"
	"log/slog"

	"github.com/miyazi/trip-planner/apps/api/internal/middleware"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
	"github.com/miyazi/trip-planner/apps/api/internal/usecase"
)

func (h *Handler) Register(ctx context.Context, req *ogen.RegisterRequest) (ogen.RegisterRes, error) {
	user, token, err := h.authUsecase.Register(ctx, req.Name, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, usecase.ErrEmailTaken) {
			slog.WarnContext(ctx, "register: email already taken", "email", req.Email)
			return &ogen.RegisterConflict{
				Code:    "CONFLICT",
				Message: "email already taken",
			}, nil
		}
		slog.ErrorContext(ctx, "register failed", "error", err)
		return &ogen.RegisterBadRequest{
			Code:    "BAD_REQUEST",
			Message: err.Error(),
		}, nil
	}

	return &ogen.AuthResponse{
		Token: token,
		User:  userToResponse(user),
	}, nil
}

func (h *Handler) Login(ctx context.Context, req *ogen.LoginRequest) (ogen.LoginRes, error) {
	user, token, err := h.authUsecase.Login(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidCredentials) {
			slog.WarnContext(ctx, "login: invalid credentials", "email", req.Email)
			return &ogen.ErrorResponse{
				Code:    "UNAUTHORIZED",
				Message: "invalid credentials",
			}, nil
		}
		slog.ErrorContext(ctx, "login failed", "error", err)
		return &ogen.ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: err.Error(),
		}, nil
	}

	return &ogen.AuthResponse{
		Token: token,
		User:  userToResponse(user),
	}, nil
}

func (h *Handler) GetMe(ctx context.Context) (ogen.GetMeRes, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return &ogen.ErrorResponse{
			Code:    "UNAUTHORIZED",
			Message: "unauthorized",
		}, nil
	}

	user, err := h.authUsecase.GetMe(ctx, userID)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			slog.WarnContext(ctx, "getMe: user not found", "userID", userID)
			return &ogen.ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "user not found",
			}, nil
		}
		slog.ErrorContext(ctx, "getMe failed", "error", err, "userID", userID)
		return &ogen.ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: err.Error(),
		}, nil
	}

	resp := userToResponse(user)
	return &resp, nil
}

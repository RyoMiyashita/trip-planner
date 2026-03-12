package handler

import (
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
)

func userToResponse(user *domain.User) ogen.UserResponse {
	return ogen.UserResponse{
		ID:        int64(user.ID),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}
}

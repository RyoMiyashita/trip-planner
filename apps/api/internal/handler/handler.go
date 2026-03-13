package handler

import (
	"github.com/miyazi/trip-planner/apps/api/internal/config"
	"github.com/miyazi/trip-planner/apps/api/internal/infrastructure/db"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
	"github.com/miyazi/trip-planner/apps/api/internal/repository"
	"github.com/miyazi/trip-planner/apps/api/internal/usecase"
)

var _ ogen.Handler = (*Handler)(nil)

type Handler struct {
	authUsecase     *usecase.AuthUsecase
	planUsecase     *usecase.PlanUsecase
	groupUsecase    *usecase.GroupUsecase
	scheduleUsecase *usecase.ScheduleUsecase
	cfg             *config.Config
}

func New(database *db.DB, cfg *config.Config) *Handler {
	sqlDB := database.SqlDB()
	userRepo := repository.NewUserRepository(sqlDB)
	planRepo := repository.NewPlanRepository(sqlDB)
	groupRepo := repository.NewGroupRepository(sqlDB)
	scheduleRepo := repository.NewScheduleRepository(sqlDB)

	return &Handler{
		authUsecase:     usecase.NewAuthUsecase(userRepo, cfg.JWTSecret),
		planUsecase:     usecase.NewPlanUsecase(planRepo, userRepo),
		groupUsecase:    usecase.NewGroupUsecase(groupRepo, userRepo),
		scheduleUsecase: usecase.NewScheduleUsecase(scheduleRepo, groupRepo),
		cfg:             cfg,
	}
}

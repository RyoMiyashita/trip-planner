package handler

import (
	"github.com/jmoiron/sqlx"
	"github.com/miyazi/trip-planner/apps/api/internal/config"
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
	db              *sqlx.DB
}

func New(db *sqlx.DB, cfg *config.Config) *Handler {
	userRepo := repository.NewUserRepository(db)
	planRepo := repository.NewPlanRepository(db)
	groupRepo := repository.NewGroupRepository(db)
	scheduleRepo := repository.NewScheduleRepository(db)

	return &Handler{
		authUsecase:     usecase.NewAuthUsecase(userRepo, cfg.JWTSecret),
		planUsecase:     usecase.NewPlanUsecase(planRepo, userRepo),
		groupUsecase:    usecase.NewGroupUsecase(groupRepo, userRepo),
		scheduleUsecase: usecase.NewScheduleUsecase(scheduleRepo, groupRepo),
		cfg:             cfg,
		db:              db,
	}
}

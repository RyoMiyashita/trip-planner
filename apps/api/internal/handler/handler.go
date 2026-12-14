package handler

import (
	"github.com/miyazi/trip-planner/apps/api/internal/config"
	"github.com/miyazi/trip-planner/apps/api/internal/infrastructure/ai"
	"github.com/miyazi/trip-planner/apps/api/internal/infrastructure/db"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
	"github.com/miyazi/trip-planner/apps/api/internal/repository"
	"github.com/miyazi/trip-planner/apps/api/internal/usecase"
)

var _ ogen.Handler = (*Handler)(nil)

type Handler struct {
	authUsecase         *usecase.AuthUsecase
	planUsecase         *usecase.PlanUsecase
	groupUsecase        *usecase.GroupUsecase
	scheduleUsecase     *usecase.ScheduleUsecase
	planActivityUsecase *usecase.PlanActivityUsecase
	planDraftUsecase    *usecase.PlanDraftUsecase
	cfg                 *config.Config
}

func New(database *db.DB, cfg *config.Config) *Handler {
	sqlDB := database.SqlDB()
	userRepo := repository.NewUserRepository(sqlDB)
	planRepo := repository.NewPlanRepository(sqlDB)
	groupRepo := repository.NewGroupRepository(sqlDB)
	scheduleRepo := repository.NewScheduleRepository(sqlDB)
	planActivityRepo := repository.NewPlanActivityRepository(sqlDB)
	planDraftRepo := repository.NewPlanDraftRepository(sqlDB)

	// Without an API key the generator stays nil and the chat endpoint
	// answers 503; saving a draft does not need the AI.
	var planDraftGenerator usecase.PlanDraftGenerator
	if cfg.AnthropicAPIKey != "" {
		planDraftGenerator = ai.NewClaudeGenerator(cfg.AnthropicAPIKey, cfg.AnthropicModel)
	}

	return &Handler{
		authUsecase:         usecase.NewAuthUsecase(userRepo, cfg.JWTSecret),
		planUsecase:         usecase.NewPlanUsecase(planRepo, userRepo),
		groupUsecase:        usecase.NewGroupUsecase(groupRepo, userRepo),
		scheduleUsecase:     usecase.NewScheduleUsecase(scheduleRepo, groupRepo),
		planActivityUsecase: usecase.NewPlanActivityUsecase(planActivityRepo, planRepo),
		planDraftUsecase: usecase.NewPlanDraftUsecase(
			planDraftGenerator, planDraftRepo, planRepo, usecase.NewDailyLimiter(cfg.AIDailyLimit),
		),
		cfg: cfg,
	}
}

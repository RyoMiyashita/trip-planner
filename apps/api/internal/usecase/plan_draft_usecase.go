package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

const (
	// PlanDraftChatMaxMessages is the longest conversation accepted in one request.
	PlanDraftChatMaxMessages = 40
	// PlanDraftChatMaxMessageLength is the longest single message, in characters.
	PlanDraftChatMaxMessageLength = 4000

	planDraftDateLayout = "2006-01-02"
)

var (
	// ErrAIUnavailable means the AI backend is not configured or failed.
	ErrAIUnavailable = errors.New("ai is unavailable")
	// ErrRateLimited means the user used up today's AI requests.
	ErrRateLimited = errors.New("daily ai request limit reached")
	// ErrInvalidInput marks an error caused by the request content.
	ErrInvalidInput = errors.New("invalid input")
)

type PlanDraftChatRole string

const (
	PlanDraftChatRoleUser      PlanDraftChatRole = "user"
	PlanDraftChatRoleAssistant PlanDraftChatRole = "assistant"
)

type PlanDraftChatMessage struct {
	Role    PlanDraftChatRole
	Content string
}

// PlanDraftGenerateInput is one chat turn handed to the AI.
type PlanDraftGenerateInput struct {
	// Messages starts with a user message and ends with the newest user message.
	Messages []PlanDraftChatMessage
	// Draft is the current draft, or nil when there is none yet.
	Draft *domain.PlanDraft
	Today time.Time
}

// PlanDraftGenerateOutput is the AI's answer to one chat turn.
type PlanDraftGenerateOutput struct {
	Reply string
	// Draft is the full replacement draft, or nil when the AI left it unchanged.
	Draft *domain.PlanDraft
}

// PlanDraftGenerator turns a conversation into a reply and an updated draft.
type PlanDraftGenerator interface {
	Generate(ctx context.Context, in PlanDraftGenerateInput) (*PlanDraftGenerateOutput, error)
}

// PlanDraftStore saves a plan and its activities as one unit.
type PlanDraftStore interface {
	CreatePlanWithActivities(ctx context.Context, plan *domain.Plan, activities []*domain.PlanActivity) error
}

// PlanFinder loads a saved plan.
type PlanFinder interface {
	FindByID(ctx context.Context, id uint64) (*domain.Plan, error)
}

// AIRateLimiter decides whether a user may make one more AI request.
type AIRateLimiter interface {
	Allow(userID uint64, now time.Time) bool
}

type PlanDraftUsecase struct {
	generator PlanDraftGenerator
	store     PlanDraftStore
	plans     PlanFinder
	limiter   AIRateLimiter
	now       func() time.Time
}

// NewPlanDraftUsecase builds the usecase. generator may be nil, in which case
// Chat reports ErrAIUnavailable and Commit keeps working. limiter may be nil
// to disable rate limiting.
func NewPlanDraftUsecase(generator PlanDraftGenerator, store PlanDraftStore, plans PlanFinder, limiter AIRateLimiter) *PlanDraftUsecase {
	return &PlanDraftUsecase{
		generator: generator,
		store:     store,
		plans:     plans,
		limiter:   limiter,
		now:       time.Now,
	}
}

type PlanDraftChatInput struct {
	Messages []PlanDraftChatMessage
	Draft    *domain.PlanDraft
}

type PlanDraftChatOutput struct {
	Reply string
	// Draft is the draft after this turn: the AI's update, or the incoming
	// draft when the AI did not change it. Nil when there is no draft yet.
	Draft *domain.PlanDraft
}

// Chat sends the conversation to the AI and returns its reply with the draft
// after this turn. Nothing is saved.
func (u *PlanDraftUsecase) Chat(ctx context.Context, userID uint64, in PlanDraftChatInput) (*PlanDraftChatOutput, error) {
	messages, err := cleanChatMessages(in.Messages)
	if err != nil {
		return nil, err
	}
	if u.generator == nil {
		return nil, ErrAIUnavailable
	}

	now := u.now()
	if u.limiter != nil && !u.limiter.Allow(userID, now) {
		return nil, ErrRateLimited
	}

	var current *domain.PlanDraft
	if in.Draft != nil {
		d := in.Draft.Normalize()
		current = &d
	}

	out, err := u.generator.Generate(ctx, PlanDraftGenerateInput{
		Messages: messages,
		Draft:    current,
		Today:    now,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAIUnavailable, err)
	}
	if out == nil || strings.TrimSpace(out.Reply) == "" {
		return nil, fmt.Errorf("%w: empty reply", ErrAIUnavailable)
	}

	result := &PlanDraftChatOutput{Reply: strings.TrimSpace(out.Reply), Draft: current}
	if out.Draft != nil {
		d := out.Draft.Normalize()
		result.Draft = &d
	}
	return result, nil
}

type CommitPlanDraftInput struct {
	Draft      domain.PlanDraft
	Visibility domain.Visibility
}

// Commit saves a draft as a plan with its activities and returns the plan.
func (u *PlanDraftUsecase) Commit(ctx context.Context, ownerID uint64, in CommitPlanDraftInput) (*domain.Plan, error) {
	draft := in.Draft.Normalize()
	if err := draft.ValidateForCommit(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}

	visibility := in.Visibility
	switch visibility {
	case "":
		visibility = domain.VisibilityPrivate
	case domain.VisibilityPublic, domain.VisibilityPrivate, domain.VisibilityLimited:
	default:
		return nil, fmt.Errorf("%w: unknown visibility %q", ErrInvalidInput, visibility)
	}

	plan := &domain.Plan{
		Title:       draft.Title,
		Description: nullString(draft.Description),
		Destination: nullString(draft.Destination),
		StartDate:   nullDate(draft.StartDate),
		EndDate:     nullDate(draft.EndDate),
		Budget:      nullInt32(draft.Budget),
		Visibility:  visibility,
		OwnerID:     ownerID,
	}

	sortOrders := draft.SortOrders()
	activities := make([]*domain.PlanActivity, 0, len(draft.Activities))
	for i, a := range draft.Activities {
		date, ok := draft.ActivityDate(a.Day)
		if !ok {
			return nil, fmt.Errorf("%w: activity %q has no date", ErrInvalidInput, a.Title)
		}
		activities = append(activities, &domain.PlanActivity{
			Date:          date,
			StartTime:     nullString(a.StartTime),
			EndTime:       nullString(a.EndTime),
			Title:         a.Title,
			Description:   nullString(a.Description),
			Location:      nullString(a.Location),
			Category:      a.Category,
			SortOrder:     sortOrders[i],
			EstimatedCost: nullInt32(a.EstimatedCost),
			Memo:          nullString(a.Memo),
			CreatedBy:     ownerID,
		})
	}

	if err := u.store.CreatePlanWithActivities(ctx, plan, activities); err != nil {
		return nil, err
	}
	return u.plans.FindByID(ctx, plan.ID)
}

// cleanChatMessages validates the conversation and shapes it for the AI: it
// drops leading assistant messages (a greeting the client shows on its own),
// so the result starts and ends with a user message.
func cleanChatMessages(messages []PlanDraftChatMessage) ([]PlanDraftChatMessage, error) {
	if len(messages) == 0 {
		return nil, fmt.Errorf("%w: messages is empty", ErrInvalidInput)
	}
	if len(messages) > PlanDraftChatMaxMessages {
		return nil, fmt.Errorf("%w: too many messages (max %d)", ErrInvalidInput, PlanDraftChatMaxMessages)
	}

	cleaned := make([]PlanDraftChatMessage, 0, len(messages))
	for _, m := range messages {
		if m.Role != PlanDraftChatRoleUser && m.Role != PlanDraftChatRoleAssistant {
			return nil, fmt.Errorf("%w: unknown role %q", ErrInvalidInput, m.Role)
		}
		content := strings.TrimSpace(m.Content)
		if content == "" {
			return nil, fmt.Errorf("%w: message content is empty", ErrInvalidInput)
		}
		if utf8.RuneCountInString(content) > PlanDraftChatMaxMessageLength {
			return nil, fmt.Errorf("%w: message is too long (max %d characters)", ErrInvalidInput, PlanDraftChatMaxMessageLength)
		}
		if len(cleaned) == 0 && m.Role == PlanDraftChatRoleAssistant {
			continue
		}
		cleaned = append(cleaned, PlanDraftChatMessage{Role: m.Role, Content: content})
	}

	if len(cleaned) == 0 || cleaned[len(cleaned)-1].Role != PlanDraftChatRoleUser {
		return nil, fmt.Errorf("%w: the last message must be from the user", ErrInvalidInput)
	}
	return cleaned, nil
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func nullInt32(v *int) sql.NullInt32 {
	if v == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(*v), Valid: true}
}

func nullDate(s string) sql.NullTime {
	if s == "" {
		return sql.NullTime{}
	}
	t, err := time.Parse(planDraftDateLayout, s)
	if err != nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t, Valid: true}
}

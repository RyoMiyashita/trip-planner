// Package ai talks to the Claude API on behalf of the usecases.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/usecase"
)

const (
	// DefaultModel is used when no model is configured.
	DefaultModel = "claude-opus-5-5"

	maxTokens      = 16000
	requestTimeout = 3 * time.Minute

	// refusalReply is shown when the model declines to answer. The draft is
	// left as it was.
	refusalReply = "ごめんなさい、その内容にはお応えできません。旅行プランについて、別の形で相談してください。"
	// draftUpdatedReply is used when the model updated the draft without a message.
	draftUpdatedReply = "プランの下書きを更新しました。"
)

// ErrIncompleteResponse means the model ran out of output tokens before it
// finished, so the reply or the draft may be cut off.
var ErrIncompleteResponse = errors.New("ai: response was cut off")

// ClaudeGenerator implements usecase.PlanDraftGenerator with the Claude API.
type ClaudeGenerator struct {
	client anthropic.Client
	model  string
}

var _ usecase.PlanDraftGenerator = (*ClaudeGenerator)(nil)

// NewClaudeGenerator builds a generator. model may be empty to use
// DefaultModel. opts are appended after the defaults, so tests can point the
// client at a local server with option.WithBaseURL.
func NewClaudeGenerator(apiKey, model string, opts ...option.RequestOption) *ClaudeGenerator {
	if model == "" {
		model = DefaultModel
	}
	clientOpts := append([]option.RequestOption{
		option.WithAPIKey(apiKey),
		option.WithRequestTimeout(requestTimeout),
	}, opts...)
	return &ClaudeGenerator{client: anthropic.NewClient(clientOpts...), model: model}
}

// Generate runs one chat turn: a single API call in which the model either
// answers in text or calls update_plan_draft with a reply and a full draft.
func (g *ClaudeGenerator) Generate(ctx context.Context, in usecase.PlanDraftGenerateInput) (*usecase.PlanDraftGenerateOutput, error) {
	messages, err := buildMessages(in)
	if err != nil {
		return nil, err
	}

	resp, err := g.client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:     g.model,
		MaxTokens: maxTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: systemPrompt}},
		Messages:  messages,
		Tools: []anthropic.BetaToolUnionParam{{OfTool: &anthropic.BetaToolParam{
			Name:        toolName,
			Description: anthropic.String(toolDescription),
			Strict:      anthropic.Bool(true),
			InputSchema: anthropic.BetaToolInputSchemaParam{
				Properties:  toolProperties(),
				Required:    []string{"draft", "reply"},
				ExtraFields: map[string]any{"additionalProperties": false},
			},
		}}},
		// Thinking is left unset: it is always on for the default model and
		// its depth follows the effort level.
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium},
		// When the model declines a request for policy reasons, let the API
		// retry it on a fallback model inside the same call.
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
	})
	if err != nil {
		return nil, fmt.Errorf("ai: create message: %w", err)
	}

	switch resp.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return &usecase.PlanDraftGenerateOutput{Reply: refusalReply}, nil
	case anthropic.BetaStopReasonMaxTokens:
		return nil, ErrIncompleteResponse
	}

	var text []string
	var toolInput string
	for _, block := range resp.Content {
		switch variant := block.AsAny().(type) {
		case anthropic.BetaTextBlock:
			if t := strings.TrimSpace(variant.Text); t != "" {
				text = append(text, t)
			}
		case anthropic.BetaToolUseBlock:
			// The prompt asks for one call per turn; if there are several the
			// last one is the model's final word on the draft.
			if variant.Name == toolName {
				toolInput = variant.JSON.Input.Raw()
			}
		}
	}

	out := &usecase.PlanDraftGenerateOutput{Reply: strings.Join(text, "\n\n")}
	if toolInput != "" {
		var call toolCall
		if err := json.Unmarshal([]byte(toolInput), &call); err != nil {
			return nil, fmt.Errorf("ai: decode %s input: %w", toolName, err)
		}
		draft := call.Draft.toDomain()
		out.Draft = &draft
		if reply := strings.TrimSpace(call.Reply); reply != "" {
			out.Reply = reply
		} else if out.Reply == "" {
			out.Reply = draftUpdatedReply
		}
	}
	if out.Reply == "" {
		return nil, errors.New("ai: response has no reply")
	}
	return out, nil
}

// buildMessages turns the conversation into API messages. History is plain
// text. Today's date and the current draft change on every request, so they
// are attached to the newest user message rather than to the system prompt.
func buildMessages(in usecase.PlanDraftGenerateInput) ([]anthropic.BetaMessageParam, error) {
	if len(in.Messages) == 0 {
		return nil, errors.New("ai: no messages")
	}
	last := len(in.Messages) - 1
	if in.Messages[last].Role != usecase.PlanDraftChatRoleUser {
		return nil, errors.New("ai: the last message must be from the user")
	}

	contextBlock, err := requestContext(in)
	if err != nil {
		return nil, err
	}

	messages := make([]anthropic.BetaMessageParam, 0, len(in.Messages))
	for i, m := range in.Messages {
		switch {
		case m.Role == usecase.PlanDraftChatRoleAssistant:
			messages = append(messages, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{
				Content: []anthropic.BetaContentBlockParamUnion{anthropic.NewBetaTextBlock(m.Content)},
			}})
		case i == last:
			messages = append(messages, anthropic.NewBetaUserMessage(
				anthropic.NewBetaTextBlock(contextBlock),
				anthropic.NewBetaTextBlock(m.Content),
			))
		default:
			messages = append(messages, anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(m.Content)))
		}
	}
	return messages, nil
}

func requestContext(in usecase.PlanDraftGenerateInput) (string, error) {
	draft := "none yet"
	if in.Draft != nil {
		b, err := json.Marshal(draftFromDomain(*in.Draft))
		if err != nil {
			return "", fmt.Errorf("ai: encode draft: %w", err)
		}
		draft = string(b)
	}
	return fmt.Sprintf(
		"<app_context>\nThis block is added by the app, not written by the person.\nToday's date: %s (%s)\nCurrent draft: %s\n</app_context>",
		in.Today.Format("2006-01-02"), in.Today.Weekday(), draft,
	), nil
}

type toolCall struct {
	Reply string    `json:"reply"`
	Draft toolDraft `json:"draft"`
}

type toolDraft struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Destination string         `json:"destination"`
	StartDate   string         `json:"start_date"`
	EndDate     string         `json:"end_date"`
	Budget      *int           `json:"budget"`
	Activities  []toolActivity `json:"activities"`
}

type toolActivity struct {
	Day           int    `json:"day"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Location      string `json:"location"`
	Category      string `json:"category"`
	EstimatedCost *int   `json:"estimated_cost"`
	Memo          string `json:"memo"`
}

func (d toolDraft) toDomain() domain.PlanDraft {
	activities := make([]domain.PlanDraftActivity, 0, len(d.Activities))
	for _, a := range d.Activities {
		activities = append(activities, domain.PlanDraftActivity{
			Day:           a.Day,
			StartTime:     a.StartTime,
			EndTime:       a.EndTime,
			Title:         a.Title,
			Description:   a.Description,
			Location:      a.Location,
			Category:      domain.PlanActivityCategory(a.Category),
			EstimatedCost: a.EstimatedCost,
			Memo:          a.Memo,
		})
	}
	return domain.PlanDraft{
		Title:       d.Title,
		Description: d.Description,
		Destination: d.Destination,
		StartDate:   d.StartDate,
		EndDate:     d.EndDate,
		Budget:      d.Budget,
		Activities:  activities,
	}
}

func draftFromDomain(d domain.PlanDraft) toolDraft {
	activities := make([]toolActivity, 0, len(d.Activities))
	for _, a := range d.Activities {
		activities = append(activities, toolActivity{
			Day:           a.Day,
			StartTime:     a.StartTime,
			EndTime:       a.EndTime,
			Title:         a.Title,
			Description:   a.Description,
			Location:      a.Location,
			Category:      string(a.Category),
			EstimatedCost: a.EstimatedCost,
			Memo:          a.Memo,
		})
	}
	return toolDraft{
		Title:       d.Title,
		Description: d.Description,
		Destination: d.Destination,
		StartDate:   d.StartDate,
		EndDate:     d.EndDate,
		Budget:      d.Budget,
		Activities:  activities,
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

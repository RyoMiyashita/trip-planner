package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/middleware"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
	"github.com/miyazi/trip-planner/apps/api/internal/usecase"
)

// These tests go through the generated ogen server, so they also cover
// routing, authentication and request validation for the draft endpoints.

const draftTestSecret = "draft-test-secret"

type stubGenerator struct {
	out   *usecase.PlanDraftGenerateOutput
	err   error
	calls int
	last  usecase.PlanDraftGenerateInput
}

func (s *stubGenerator) Generate(_ context.Context, in usecase.PlanDraftGenerateInput) (*usecase.PlanDraftGenerateOutput, error) {
	s.calls++
	s.last = in
	return s.out, s.err
}

type stubStore struct {
	err        error
	plan       *domain.Plan
	activities []*domain.PlanActivity
}

func (s *stubStore) CreatePlanWithActivities(_ context.Context, plan *domain.Plan, activities []*domain.PlanActivity) error {
	if s.err != nil {
		return s.err
	}
	plan.ID = 42
	plan.CreatedAt = time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	plan.UpdatedAt = plan.CreatedAt
	s.plan = plan
	s.activities = activities
	return nil
}

func (s *stubStore) FindByID(context.Context, uint64) (*domain.Plan, error) {
	return s.plan, nil
}

type stubLimiter struct{ allow bool }

func (s stubLimiter) Allow(uint64, time.Time) bool { return s.allow }

func newDraftServer(t *testing.T, gen usecase.PlanDraftGenerator, store *stubStore, limiter usecase.AIRateLimiter) http.Handler {
	t.Helper()
	h := &Handler{planDraftUsecase: usecase.NewPlanDraftUsecase(gen, store, store, limiter)}
	srv, err := ogen.NewServer(h, middleware.NewSecurityHandler(draftTestSecret))
	if err != nil {
		t.Fatalf("ogen.NewServer: %v", err)
	}
	return srv
}

func draftToken(t *testing.T, userID string) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString([]byte(draftTestSecret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func postJSON(t *testing.T, srv http.Handler, path, token, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var decoded map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
			t.Fatalf("response is not JSON (%d): %s", rec.Code, rec.Body.String())
		}
	}
	return rec.Code, decoded
}

const chatPath = "/api/v1/plan-drafts/chat"
const commitPath = "/api/v1/plan-drafts/commit"

func TestChatPlanDraft(t *testing.T) {
	t.Run("returns the reply and the draft", func(t *testing.T) {
		cost := 8000
		gen := &stubGenerator{out: &usecase.PlanDraftGenerateOutput{
			Reply: "長野の案を作ったよ",
			Draft: &domain.PlanDraft{
				Title:     "長野の旅",
				StartDate: "2027-01-10",
				Activities: []domain.PlanDraftActivity{
					{Day: 1, StartTime: "09:00", Title: "新幹線", Category: "transport", EstimatedCost: &cost},
				},
			},
		}}
		srv := newDraftServer(t, gen, &stubStore{}, stubLimiter{allow: true})

		code, body := postJSON(t, srv, chatPath, draftToken(t, "7"),
			`{"messages":[{"role":"user","content":"長野行きたい"}]}`)
		if code != http.StatusOK {
			t.Fatalf("status = %d, body = %v", code, body)
		}
		if body["reply"] != "長野の案を作ったよ" {
			t.Errorf("reply = %v", body["reply"])
		}
		draft, _ := body["draft"].(map[string]any)
		if draft["title"] != "長野の旅" || draft["start_date"] != "2027-01-10" || draft["end_date"] != "2027-01-10" {
			t.Errorf("draft = %v", draft)
		}
		if _, ok := draft["description"]; ok {
			t.Errorf("an empty description was sent: %v", draft)
		}
		activities, _ := draft["activities"].([]any)
		if len(activities) != 1 {
			t.Fatalf("activities = %v", draft["activities"])
		}
		a, _ := activities[0].(map[string]any)
		if a["day"] != float64(1) || a["start_time"] != "09:00" || a["category"] != "transport" || a["estimated_cost"] != float64(8000) {
			t.Errorf("activity = %v", a)
		}
	})

	t.Run("passes the conversation and the current draft to the AI", func(t *testing.T) {
		gen := &stubGenerator{out: &usecase.PlanDraftGenerateOutput{Reply: "いいね"}}
		srv := newDraftServer(t, gen, &stubStore{}, stubLimiter{allow: true})

		code, body := postJSON(t, srv, chatPath, draftToken(t, "7"), `{
			"messages":[
				{"role":"user","content":"金沢"},
				{"role":"assistant","content":"1泊2日でどう？"},
				{"role":"user","content":"いいね"}],
			"draft":{"title":"金沢の旅","start_date":"2027-02-01","budget":60000,
				"activities":[{"day":1,"title":"近江町市場","category":"meal"}]}}`)
		if code != http.StatusOK {
			t.Fatalf("status = %d, body = %v", code, body)
		}
		if len(gen.last.Messages) != 3 || gen.last.Messages[2].Content != "いいね" {
			t.Errorf("messages = %+v", gen.last.Messages)
		}
		d := gen.last.Draft
		if d == nil || d.Title != "金沢の旅" || d.StartDate != "2027-02-01" || d.Budget == nil || *d.Budget != 60000 || len(d.Activities) != 1 {
			t.Errorf("draft given to the AI = %+v", d)
		}
		// The AI changed nothing, so the current draft comes back.
		draft, _ := body["draft"].(map[string]any)
		if draft["title"] != "金沢の旅" {
			t.Errorf("returned draft = %v", body["draft"])
		}
	})

	t.Run("omits the draft when there is none", func(t *testing.T) {
		gen := &stubGenerator{out: &usecase.PlanDraftGenerateOutput{Reply: "どこに行く？"}}
		srv := newDraftServer(t, gen, &stubStore{}, stubLimiter{allow: true})

		code, body := postJSON(t, srv, chatPath, draftToken(t, "7"), `{"messages":[{"role":"user","content":"旅行"}]}`)
		if code != http.StatusOK {
			t.Fatalf("status = %d", code)
		}
		if _, ok := body["draft"]; ok {
			t.Errorf("draft = %v, want it absent", body["draft"])
		}
	})

	t.Run("401 without a token, and the AI is not called", func(t *testing.T) {
		gen := &stubGenerator{out: &usecase.PlanDraftGenerateOutput{Reply: "x"}}
		srv := newDraftServer(t, gen, &stubStore{}, stubLimiter{allow: true})

		for _, token := range []string{"", "not-a-token"} {
			code, _ := postJSON(t, srv, chatPath, token, `{"messages":[{"role":"user","content":"a"}]}`)
			if code != http.StatusUnauthorized {
				t.Errorf("token %q: status = %d, want 401", token, code)
			}
		}
		if gen.calls != 0 {
			t.Error("the AI was called without authentication")
		}
	})

	t.Run("503 AI_UNAVAILABLE when no API key is configured", func(t *testing.T) {
		srv := newDraftServer(t, nil, &stubStore{}, stubLimiter{allow: true})

		code, body := postJSON(t, srv, chatPath, draftToken(t, "7"), `{"messages":[{"role":"user","content":"a"}]}`)
		if code != http.StatusServiceUnavailable || body["code"] != "AI_UNAVAILABLE" {
			t.Errorf("status = %d, body = %v", code, body)
		}
	})

	t.Run("503 hides the upstream error text", func(t *testing.T) {
		gen := &stubGenerator{err: errors.New("upstream said: secret detail")}
		srv := newDraftServer(t, gen, &stubStore{}, stubLimiter{allow: true})

		code, body := postJSON(t, srv, chatPath, draftToken(t, "7"), `{"messages":[{"role":"user","content":"a"}]}`)
		if code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d", code)
		}
		if msg, _ := body["message"].(string); strings.Contains(msg, "secret detail") {
			t.Errorf("message leaks the cause: %q", msg)
		}
	})

	t.Run("429 when the daily limit is used up", func(t *testing.T) {
		gen := &stubGenerator{out: &usecase.PlanDraftGenerateOutput{Reply: "x"}}
		srv := newDraftServer(t, gen, &stubStore{}, stubLimiter{allow: false})

		code, body := postJSON(t, srv, chatPath, draftToken(t, "7"), `{"messages":[{"role":"user","content":"a"}]}`)
		if code != http.StatusTooManyRequests || body["code"] != "RATE_LIMITED" {
			t.Errorf("status = %d, body = %v", code, body)
		}
		if gen.calls != 0 {
			t.Error("the AI was called over the limit")
		}
	})

	bad := map[string]string{
		"no messages":              `{"messages":[]}`,
		"last message from the AI": `{"messages":[{"role":"user","content":"a"},{"role":"assistant","content":"b"}]}`,
		"unknown role":             `{"messages":[{"role":"system","content":"a"}]}`,
		"empty content":            `{"messages":[{"role":"user","content":""}]}`,
		"blank content":            `{"messages":[{"role":"user","content":"   "}]}`,
		"bad draft date":           `{"messages":[{"role":"user","content":"a"}],"draft":{"title":"t","start_date":"2027-13-40","activities":[]}}`,
		"day out of range":         `{"messages":[{"role":"user","content":"a"}],"draft":{"title":"t","activities":[{"day":0,"title":"x","category":"meal"}]}}`,
		"unknown category":         `{"messages":[{"role":"user","content":"a"}],"draft":{"title":"t","activities":[{"day":1,"title":"x","category":"nap"}]}}`,
		"not JSON":                 `{"messages":`,
	}
	for name, body := range bad {
		t.Run("400 for "+name, func(t *testing.T) {
			gen := &stubGenerator{out: &usecase.PlanDraftGenerateOutput{Reply: "x"}}
			srv := newDraftServer(t, gen, &stubStore{}, stubLimiter{allow: true})

			code, _ := postJSON(t, srv, chatPath, draftToken(t, "7"), body)
			if code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", code)
			}
			if gen.calls != 0 {
				t.Error("the AI was called for a bad request")
			}
		})
	}
}

func TestCommitPlanDraft(t *testing.T) {
	t.Run("saves the draft and returns the plan", func(t *testing.T) {
		store := &stubStore{}
		// No generator: saving must work without the AI.
		srv := newDraftServer(t, nil, store, stubLimiter{allow: false})

		code, body := postJSON(t, srv, commitPath, draftToken(t, "7"), `{
			"draft":{"title":"長野の旅","destination":"長野","start_date":"2027-01-10",
				"activities":[
					{"day":2,"start_time":"10:00","title":"善光寺","category":"sightseeing"},
					{"day":1,"start_time":"09:00","title":"新幹線","category":"transport"}]}}`)
		if code != http.StatusCreated {
			t.Fatalf("status = %d, body = %v", code, body)
		}
		plan, _ := body["plan"].(map[string]any)
		if plan["id"] != float64(42) || plan["title"] != "長野の旅" || plan["visibility"] != "private" || plan["owner_id"] != float64(7) {
			t.Errorf("plan = %v", plan)
		}
		if plan["start_date"] != "2027-01-10" || plan["end_date"] != "2027-01-11" {
			t.Errorf("dates = %v to %v", plan["start_date"], plan["end_date"])
		}
		if len(store.activities) != 2 || store.activities[0].Title != "新幹線" ||
			store.activities[1].Date.Format("2006-01-02") != "2027-01-11" {
			t.Errorf("saved activities = %+v", store.activities)
		}
	})

	t.Run("uses the requested visibility", func(t *testing.T) {
		store := &stubStore{}
		srv := newDraftServer(t, nil, store, nil)

		code, body := postJSON(t, srv, commitPath, draftToken(t, "7"),
			`{"draft":{"title":"旅","activities":[]},"visibility":"public"}`)
		if code != http.StatusCreated {
			t.Fatalf("status = %d, body = %v", code, body)
		}
		if store.plan.Visibility != domain.VisibilityPublic {
			t.Errorf("visibility = %q", store.plan.Visibility)
		}
	})

	t.Run("401 without a token, and nothing is saved", func(t *testing.T) {
		store := &stubStore{}
		srv := newDraftServer(t, nil, store, nil)

		code, _ := postJSON(t, srv, commitPath, "", `{"draft":{"title":"旅","activities":[]}}`)
		if code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", code)
		}
		if store.plan != nil {
			t.Error("a plan was saved without authentication")
		}
	})

	bad := map[string]string{
		"blank title":                     `{"draft":{"title":"  ","activities":[]}}`,
		"activities without a start date": `{"draft":{"title":"旅","activities":[{"day":1,"title":"散歩","category":"activity"}]}}`,
		"unknown visibility":              `{"draft":{"title":"旅","activities":[]},"visibility":"secret"}`,
		"missing draft":                   `{}`,
		"missing activities":              `{"draft":{"title":"旅"}}`,
	}
	for name, body := range bad {
		t.Run("400 for "+name, func(t *testing.T) {
			store := &stubStore{}
			srv := newDraftServer(t, nil, store, nil)

			code, _ := postJSON(t, srv, commitPath, draftToken(t, "7"), body)
			if code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", code)
			}
			if store.plan != nil {
				t.Error("an invalid draft was saved")
			}
		})
	}

	t.Run("500 when saving fails", func(t *testing.T) {
		srv := newDraftServer(t, nil, &stubStore{err: errors.New("db down")}, nil)

		code, _ := postJSON(t, srv, commitPath, draftToken(t, "7"), `{"draft":{"title":"旅","activities":[]}}`)
		if code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", code)
		}
	})
}

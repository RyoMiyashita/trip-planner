package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type fakeGenerator struct {
	out   *PlanDraftGenerateOutput
	err   error
	calls []PlanDraftGenerateInput
}

func (f *fakeGenerator) Generate(_ context.Context, in PlanDraftGenerateInput) (*PlanDraftGenerateOutput, error) {
	f.calls = append(f.calls, in)
	return f.out, f.err
}

type fakeStore struct {
	err        error
	plan       *domain.Plan
	activities []*domain.PlanActivity
}

func (f *fakeStore) CreatePlanWithActivities(_ context.Context, plan *domain.Plan, activities []*domain.PlanActivity) error {
	if f.err != nil {
		return f.err
	}
	plan.ID = 42
	f.plan = plan
	f.activities = activities
	return nil
}

func (f *fakeStore) FindByID(_ context.Context, id uint64) (*domain.Plan, error) {
	if f.plan == nil || f.plan.ID != id {
		return nil, ErrNotFound
	}
	return f.plan, nil
}

type fakeLimiter struct{ allow bool }

func (f fakeLimiter) Allow(uint64, time.Time) bool { return f.allow }

func userMessage(content string) PlanDraftChatMessage {
	return PlanDraftChatMessage{Role: PlanDraftChatRoleUser, Content: content}
}

func assistantMessage(content string) PlanDraftChatMessage {
	return PlanDraftChatMessage{Role: PlanDraftChatRoleAssistant, Content: content}
}

func intPtr(v int) *int { return &v }

func TestPlanDraftUsecaseChat(t *testing.T) {
	today := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)

	t.Run("returns the reply and the normalized draft from the AI", func(t *testing.T) {
		gen := &fakeGenerator{out: &PlanDraftGenerateOutput{
			Reply: "  長野2泊3日の案を作ったよ  ",
			Draft: &domain.PlanDraft{
				Title:     "  長野の旅  ",
				StartDate: "2027-01-10",
				Activities: []domain.PlanDraftActivity{
					{Day: 2, Title: "善光寺", Category: "sightseeing"},
					{Day: 1, StartTime: "9:00", Title: "新幹線で長野へ", Category: "unknown"},
					{Day: 1, Title: "   ", Category: "meal"},
				},
			},
		}}
		u := NewPlanDraftUsecase(gen, &fakeStore{}, &fakeStore{}, nil)
		u.now = func() time.Time { return today }

		out, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
			Messages: []PlanDraftChatMessage{userMessage("長野行きたい")},
		})
		if err != nil {
			t.Fatalf("Chat: %v", err)
		}
		if out.Reply != "長野2泊3日の案を作ったよ" {
			t.Errorf("reply = %q", out.Reply)
		}
		if out.Draft == nil {
			t.Fatal("draft is nil")
		}
		if out.Draft.Title != "長野の旅" {
			t.Errorf("title = %q", out.Draft.Title)
		}
		if len(out.Draft.Activities) != 2 {
			t.Fatalf("activities = %d, want 2 (the blank one is dropped)", len(out.Draft.Activities))
		}
		first := out.Draft.Activities[0]
		if first.Day != 1 || first.StartTime != "09:00" || first.Category != domain.PlanActivityCategoryActivity {
			t.Errorf("first activity = %+v", first)
		}
		if out.Draft.EndDate != "2027-01-11" {
			t.Errorf("end date = %q, want it extended to the last activity day", out.Draft.EndDate)
		}
		if len(gen.calls) != 1 || !gen.calls[0].Today.Equal(today) {
			t.Errorf("generator calls = %+v", gen.calls)
		}
	})

	t.Run("keeps the incoming draft when the AI does not change it", func(t *testing.T) {
		gen := &fakeGenerator{out: &PlanDraftGenerateOutput{Reply: "いいね"}}
		u := NewPlanDraftUsecase(gen, &fakeStore{}, &fakeStore{}, nil)

		out, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
			Messages: []PlanDraftChatMessage{userMessage("どう思う？")},
			Draft:    &domain.PlanDraft{Title: " 金沢 ", Budget: intPtr(-5)},
		})
		if err != nil {
			t.Fatalf("Chat: %v", err)
		}
		if out.Draft == nil || out.Draft.Title != "金沢" || out.Draft.Budget != nil {
			t.Errorf("draft = %+v, want the normalized incoming draft", out.Draft)
		}
		if got := gen.calls[0].Draft; got == nil || got.Title != "金沢" {
			t.Errorf("generator got draft %+v, want the normalized one", got)
		}
	})

	t.Run("has no draft when there was none and the AI made none", func(t *testing.T) {
		gen := &fakeGenerator{out: &PlanDraftGenerateOutput{Reply: "どこに行きたい？"}}
		u := NewPlanDraftUsecase(gen, &fakeStore{}, &fakeStore{}, nil)

		out, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
			Messages: []PlanDraftChatMessage{userMessage("旅行したい")},
		})
		if err != nil {
			t.Fatalf("Chat: %v", err)
		}
		if out.Draft != nil {
			t.Errorf("draft = %+v, want nil", out.Draft)
		}
	})

	t.Run("drops a leading assistant greeting", func(t *testing.T) {
		gen := &fakeGenerator{out: &PlanDraftGenerateOutput{Reply: "ok"}}
		u := NewPlanDraftUsecase(gen, &fakeStore{}, &fakeStore{}, nil)

		_, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
			Messages: []PlanDraftChatMessage{
				assistantMessage("どんな旅行にする？"),
				userMessage(" 温泉 "),
				assistantMessage("箱根はどう？"),
				userMessage("いいね"),
			},
		})
		if err != nil {
			t.Fatalf("Chat: %v", err)
		}
		got := gen.calls[0].Messages
		if len(got) != 3 || got[0] != userMessage("温泉") || got[2] != userMessage("いいね") {
			t.Errorf("messages = %+v", got)
		}
	})

	invalid := map[string][]PlanDraftChatMessage{
		"no messages":                 nil,
		"last is assistant":           {userMessage("a"), assistantMessage("b")},
		"only assistant":              {assistantMessage("a")},
		"blank content":               {userMessage("   ")},
		"unknown role":                {{Role: "system", Content: "a"}},
		"message too long":            {userMessage(strings.Repeat("あ", PlanDraftChatMaxMessageLength+1))},
		"too many messages":           make([]PlanDraftChatMessage, PlanDraftChatMaxMessages+1),
		"blank message in the middle": {userMessage("a"), assistantMessage(""), userMessage("b")},
	}
	for name, messages := range invalid {
		t.Run("rejects "+name, func(t *testing.T) {
			gen := &fakeGenerator{out: &PlanDraftGenerateOutput{Reply: "ok"}}
			u := NewPlanDraftUsecase(gen, &fakeStore{}, &fakeStore{}, nil)

			_, err := u.Chat(context.Background(), 1, PlanDraftChatInput{Messages: messages})
			if !errors.Is(err, ErrInvalidInput) {
				t.Errorf("err = %v, want ErrInvalidInput", err)
			}
			if len(gen.calls) != 0 {
				t.Error("the AI was called for an invalid request")
			}
		})
	}

	t.Run("accepts a message of exactly the maximum length", func(t *testing.T) {
		gen := &fakeGenerator{out: &PlanDraftGenerateOutput{Reply: "ok"}}
		u := NewPlanDraftUsecase(gen, &fakeStore{}, &fakeStore{}, nil)

		_, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
			Messages: []PlanDraftChatMessage{userMessage(strings.Repeat("あ", PlanDraftChatMaxMessageLength))},
		})
		if err != nil {
			t.Errorf("Chat: %v", err)
		}
	})

	t.Run("reports ErrAIUnavailable without a generator", func(t *testing.T) {
		u := NewPlanDraftUsecase(nil, &fakeStore{}, &fakeStore{}, fakeLimiter{allow: true})

		_, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
			Messages: []PlanDraftChatMessage{userMessage("a")},
		})
		if !errors.Is(err, ErrAIUnavailable) {
			t.Errorf("err = %v, want ErrAIUnavailable", err)
		}
	})

	t.Run("reports ErrRateLimited and does not call the AI", func(t *testing.T) {
		gen := &fakeGenerator{out: &PlanDraftGenerateOutput{Reply: "ok"}}
		u := NewPlanDraftUsecase(gen, &fakeStore{}, &fakeStore{}, fakeLimiter{allow: false})

		_, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
			Messages: []PlanDraftChatMessage{userMessage("a")},
		})
		if !errors.Is(err, ErrRateLimited) {
			t.Errorf("err = %v, want ErrRateLimited", err)
		}
		if len(gen.calls) != 0 {
			t.Error("the AI was called for a rate limited request")
		}
	})

	t.Run("wraps a generator failure as ErrAIUnavailable", func(t *testing.T) {
		cause := errors.New("upstream 529")
		u := NewPlanDraftUsecase(&fakeGenerator{err: cause}, &fakeStore{}, &fakeStore{}, nil)

		_, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
			Messages: []PlanDraftChatMessage{userMessage("a")},
		})
		if !errors.Is(err, ErrAIUnavailable) || !errors.Is(err, cause) {
			t.Errorf("err = %v, want ErrAIUnavailable wrapping the cause", err)
		}
	})

	for name, out := range map[string]*PlanDraftGenerateOutput{
		"nil output":  nil,
		"blank reply": {Reply: "  "},
	} {
		t.Run("treats "+name+" as ErrAIUnavailable", func(t *testing.T) {
			u := NewPlanDraftUsecase(&fakeGenerator{out: out}, &fakeStore{}, &fakeStore{}, nil)

			_, err := u.Chat(context.Background(), 1, PlanDraftChatInput{
				Messages: []PlanDraftChatMessage{userMessage("a")},
			})
			if !errors.Is(err, ErrAIUnavailable) {
				t.Errorf("err = %v, want ErrAIUnavailable", err)
			}
		})
	}
}

func TestPlanDraftUsecaseCommit(t *testing.T) {
	t.Run("saves the plan with dated, ordered activities", func(t *testing.T) {
		store := &fakeStore{}
		u := NewPlanDraftUsecase(nil, store, store, nil)

		plan, err := u.Commit(context.Background(), 7, CommitPlanDraftInput{
			Draft: domain.PlanDraft{
				Title:       " 長野の旅 ",
				Destination: "長野",
				StartDate:   "2027-01-10",
				Budget:      intPtr(60000),
				Activities: []domain.PlanDraftActivity{
					{Day: 2, StartTime: "10:00", Title: "善光寺", Category: "sightseeing", EstimatedCost: intPtr(500)},
					{Day: 1, StartTime: "12:00", Title: "そば", Category: "meal"},
					{Day: 1, StartTime: "09:00", EndTime: "10:30", Title: "新幹線", Category: "transport", Memo: "指定席"},
				},
			},
		})
		if err != nil {
			t.Fatalf("Commit: %v", err)
		}
		if plan.ID != 42 || plan.Title != "長野の旅" || plan.OwnerID != 7 {
			t.Errorf("plan = %+v", plan)
		}
		if plan.Visibility != domain.VisibilityPrivate {
			t.Errorf("visibility = %q, want private by default", plan.Visibility)
		}
		if !plan.Destination.Valid || plan.Description.Valid {
			t.Errorf("destination valid = %v, description valid = %v", plan.Destination.Valid, plan.Description.Valid)
		}
		if !plan.StartDate.Valid || plan.StartDate.Time.Format("2006-01-02") != "2027-01-10" {
			t.Errorf("start date = %+v", plan.StartDate)
		}
		if !plan.EndDate.Valid || plan.EndDate.Time.Format("2006-01-02") != "2027-01-11" {
			t.Errorf("end date = %+v, want the last activity day", plan.EndDate)
		}
		if !plan.Budget.Valid || plan.Budget.Int32 != 60000 {
			t.Errorf("budget = %+v", plan.Budget)
		}

		type row struct {
			date, start, title string
			order              int32
		}
		var got []row
		for _, a := range store.activities {
			if a.CreatedBy != 7 {
				t.Errorf("activity %q created by %d, want 7", a.Title, a.CreatedBy)
			}
			got = append(got, row{a.Date.Format("2006-01-02"), a.StartTime.String, a.Title, a.SortOrder})
		}
		want := []row{
			{"2027-01-10", "09:00", "新幹線", 0},
			{"2027-01-10", "12:00", "そば", 1},
			{"2027-01-11", "10:00", "善光寺", 0},
		}
		if len(got) != len(want) {
			t.Fatalf("activities = %+v, want %+v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("activity %d = %+v, want %+v", i, got[i], want[i])
			}
		}
		if a := store.activities[0]; !a.EndTime.Valid || !a.Memo.Valid || a.Location.Valid || a.EstimatedCost.Valid {
			t.Errorf("optional fields of the first activity = %+v", a)
		}
		if a := store.activities[2]; !a.EstimatedCost.Valid || a.EstimatedCost.Int32 != 500 {
			t.Errorf("estimated cost = %+v", a.EstimatedCost)
		}
	})

	t.Run("saves a plan without activities and without dates", func(t *testing.T) {
		store := &fakeStore{}
		u := NewPlanDraftUsecase(nil, store, store, nil)

		plan, err := u.Commit(context.Background(), 7, CommitPlanDraftInput{
			Draft:      domain.PlanDraft{Title: "いつか行く旅"},
			Visibility: domain.VisibilityPublic,
		})
		if err != nil {
			t.Fatalf("Commit: %v", err)
		}
		if plan.Visibility != domain.VisibilityPublic || plan.StartDate.Valid || len(store.activities) != 0 {
			t.Errorf("plan = %+v, activities = %d", plan, len(store.activities))
		}
	})

	invalid := map[string]CommitPlanDraftInput{
		"blank title": {Draft: domain.PlanDraft{Title: "  "}},
		"activities without a start date": {Draft: domain.PlanDraft{
			Title:      "旅",
			Activities: []domain.PlanDraftActivity{{Day: 1, Title: "散歩", Category: "activity"}},
		}},
		"unknown visibility": {Draft: domain.PlanDraft{Title: "旅"}, Visibility: "secret"},
	}
	for name, in := range invalid {
		t.Run("rejects "+name, func(t *testing.T) {
			store := &fakeStore{}
			u := NewPlanDraftUsecase(nil, store, store, nil)

			_, err := u.Commit(context.Background(), 7, in)
			if !errors.Is(err, ErrInvalidInput) {
				t.Errorf("err = %v, want ErrInvalidInput", err)
			}
			if store.plan != nil {
				t.Error("an invalid draft was saved")
			}
		})
	}

	t.Run("returns the store error", func(t *testing.T) {
		cause := errors.New("db down")
		store := &fakeStore{err: cause}
		u := NewPlanDraftUsecase(nil, store, store, nil)

		_, err := u.Commit(context.Background(), 7, CommitPlanDraftInput{Draft: domain.PlanDraft{Title: "旅"}})
		if !errors.Is(err, cause) || errors.Is(err, ErrInvalidInput) {
			t.Errorf("err = %v, want the store error and not ErrInvalidInput", err)
		}
	})
}

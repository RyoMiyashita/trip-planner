package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
	"github.com/miyazi/trip-planner/apps/api/internal/usecase"
)

// These tests never reach the real API: the client is pointed at a local
// server that records the request and plays back a canned response.

type capturedRequest struct {
	path string
	// auth is the Authorization header: this SDK version sends the API key
	// as a bearer token.
	auth string
	beta string
	body map[string]any
}

func newTestGenerator(t *testing.T, status int, response string) (*ClaudeGenerator, *capturedRequest) {
	t.Helper()
	captured := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.path = r.URL.Path
		captured.auth = r.Header.Get("Authorization")
		captured.beta = strings.Join(r.Header.Values("Anthropic-Beta"), ",")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request: %v", err)
		}
		if err := json.Unmarshal(raw, &captured.body); err != nil {
			t.Errorf("request is not JSON: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(srv.Close)

	g := NewClaudeGenerator("test-key", "", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
	return g, captured
}

func messageResponse(stopReason string, content ...map[string]any) string {
	b, _ := json.Marshal(map[string]any{
		"id":            "msg_test",
		"type":          "message",
		"role":          "assistant",
		"model":         DefaultModel,
		"content":       content,
		"stop_reason":   stopReason,
		"stop_sequence": nil,
		"usage":         map[string]any{"input_tokens": 10, "output_tokens": 10},
	})
	return string(b)
}

func textBlock(text string) map[string]any {
	return map[string]any{"type": "text", "text": text}
}

func toolUseBlock(input map[string]any) map[string]any {
	return map[string]any{"type": "tool_use", "id": "toolu_test", "name": toolName, "input": input}
}

func sampleToolInput(reply string) map[string]any {
	return map[string]any{
		"reply": reply,
		"draft": map[string]any{
			"title":       "長野の旅",
			"description": "",
			"destination": "長野",
			"start_date":  "2027-01-10",
			"end_date":    "",
			"budget":      nil,
			"activities": []any{
				map[string]any{
					"day": 1, "start_time": "09:00", "end_time": "", "title": "新幹線で長野へ",
					"description": "", "location": "東京駅", "category": "transport",
					"estimated_cost": 8000, "memo": "",
				},
			},
		},
	}
}

func chatInput(draft *domain.PlanDraft, messages ...usecase.PlanDraftChatMessage) usecase.PlanDraftGenerateInput {
	return usecase.PlanDraftGenerateInput{
		Messages: messages,
		Draft:    draft,
		Today:    time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC),
	}
}

func user(content string) usecase.PlanDraftChatMessage {
	return usecase.PlanDraftChatMessage{Role: usecase.PlanDraftChatRoleUser, Content: content}
}

func assistant(content string) usecase.PlanDraftChatMessage {
	return usecase.PlanDraftChatMessage{Role: usecase.PlanDraftChatRoleAssistant, Content: content}
}

func TestGenerateReadsTheToolCall(t *testing.T) {
	g, _ := newTestGenerator(t, http.StatusOK, messageResponse("tool_use",
		textBlock("考え中のメモ"),
		toolUseBlock(sampleToolInput("長野の案を作ったよ")),
	))

	out, err := g.Generate(context.Background(), chatInput(nil, user("長野行きたい")))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if out.Reply != "長野の案を作ったよ" {
		t.Errorf("reply = %q, want the tool's reply", out.Reply)
	}
	if out.Draft == nil {
		t.Fatal("draft is nil")
	}
	if out.Draft.Title != "長野の旅" || out.Draft.StartDate != "2027-01-10" || out.Draft.Budget != nil {
		t.Errorf("draft = %+v", out.Draft)
	}
	if len(out.Draft.Activities) != 1 {
		t.Fatalf("activities = %d", len(out.Draft.Activities))
	}
	a := out.Draft.Activities[0]
	if a.Day != 1 || a.StartTime != "09:00" || a.Category != domain.PlanActivityCategoryTransport ||
		a.Location != "東京駅" || a.EstimatedCost == nil || *a.EstimatedCost != 8000 {
		t.Errorf("activity = %+v", a)
	}
}

func TestGenerateReplyFallbacks(t *testing.T) {
	t.Run("text only leaves the draft unchanged", func(t *testing.T) {
		g, _ := newTestGenerator(t, http.StatusOK, messageResponse("end_turn", textBlock("何泊にする？")))

		out, err := g.Generate(context.Background(), chatInput(nil, user("長野行きたい")))
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		if out.Reply != "何泊にする？" || out.Draft != nil {
			t.Errorf("out = %+v", out)
		}
	})

	t.Run("an empty tool reply falls back to the text", func(t *testing.T) {
		g, _ := newTestGenerator(t, http.StatusOK, messageResponse("tool_use",
			textBlock("更新したよ"), toolUseBlock(sampleToolInput("  "))))

		out, err := g.Generate(context.Background(), chatInput(nil, user("a")))
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		if out.Reply != "更新したよ" || out.Draft == nil {
			t.Errorf("out = %+v", out)
		}
	})

	t.Run("a tool call with no words at all gets a default reply", func(t *testing.T) {
		g, _ := newTestGenerator(t, http.StatusOK, messageResponse("tool_use", toolUseBlock(sampleToolInput(""))))

		out, err := g.Generate(context.Background(), chatInput(nil, user("a")))
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		if out.Reply != draftUpdatedReply || out.Draft == nil {
			t.Errorf("out = %+v", out)
		}
	})

	t.Run("a refusal gives a fixed reply and no draft", func(t *testing.T) {
		g, _ := newTestGenerator(t, http.StatusOK, messageResponse("refusal"))

		out, err := g.Generate(context.Background(), chatInput(nil, user("a")))
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		if out.Reply != refusalReply || out.Draft != nil {
			t.Errorf("out = %+v", out)
		}
	})
}

func TestGenerateErrors(t *testing.T) {
	t.Run("a cut off response is an error, not a half draft", func(t *testing.T) {
		g, _ := newTestGenerator(t, http.StatusOK, messageResponse("max_tokens", textBlock("途中まで")))

		_, err := g.Generate(context.Background(), chatInput(nil, user("a")))
		if !errors.Is(err, ErrIncompleteResponse) {
			t.Errorf("err = %v, want ErrIncompleteResponse", err)
		}
	})

	t.Run("an empty response is an error", func(t *testing.T) {
		g, _ := newTestGenerator(t, http.StatusOK, messageResponse("end_turn"))

		if _, err := g.Generate(context.Background(), chatInput(nil, user("a"))); err == nil {
			t.Error("no error for a response without a reply")
		}
	})

	t.Run("an API error is returned", func(t *testing.T) {
		g, _ := newTestGenerator(t, http.StatusInternalServerError,
			`{"type":"error","error":{"type":"api_error","message":"boom"}}`)

		if _, err := g.Generate(context.Background(), chatInput(nil, user("a"))); err == nil {
			t.Error("no error for a 500 response")
		}
	})

	t.Run("a conversation that does not end with the user is refused before any call", func(t *testing.T) {
		g, captured := newTestGenerator(t, http.StatusOK, messageResponse("end_turn", textBlock("x")))

		if _, err := g.Generate(context.Background(), chatInput(nil, user("a"), assistant("b"))); err == nil {
			t.Error("no error")
		}
		if _, err := g.Generate(context.Background(), chatInput(nil)); err == nil {
			t.Error("no error for an empty conversation")
		}
		if captured.path != "" {
			t.Error("the API was called")
		}
	})
}

func TestGenerateRequest(t *testing.T) {
	g, captured := newTestGenerator(t, http.StatusOK, messageResponse("end_turn", textBlock("ok")))
	budget := 60000
	draft := &domain.PlanDraft{
		Title:  "金沢の旅",
		Budget: &budget,
		Activities: []domain.PlanDraftActivity{
			{Day: 1, Title: "近江町市場", Category: domain.PlanActivityCategoryMeal},
		},
	}

	_, err := g.Generate(context.Background(), chatInput(draft,
		user("金沢に行きたい"), assistant("1泊2日でどう？"), user("2日目を足して")))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if captured.path != "/v1/messages" {
		t.Errorf("path = %q", captured.path)
	}
	if captured.auth != "Bearer test-key" {
		t.Errorf("the configured API key was not sent")
	}
	if !strings.Contains(captured.beta, "server-side-fallback-2026-07-01") {
		t.Errorf("beta header = %q, want the fallback beta", captured.beta)
	}

	body := captured.body
	if body["model"] != DefaultModel {
		t.Errorf("model = %v", body["model"])
	}
	if body["max_tokens"] != float64(maxTokens) {
		t.Errorf("max_tokens = %v", body["max_tokens"])
	}
	if body["fallbacks"] != "default" {
		t.Errorf("fallbacks = %v", body["fallbacks"])
	}
	if effort := dig(body, "output_config", "effort"); effort != "medium" {
		t.Errorf("effort = %v", effort)
	}
	for _, key := range []string{"thinking", "tool_choice", "temperature"} {
		if _, ok := body[key]; ok {
			t.Errorf("request sets %q, which the default model rejects or does not need", key)
		}
	}

	system, _ := json.Marshal(body["system"])
	if !strings.Contains(string(system), "trip planning partner") {
		t.Errorf("system prompt is missing: %s", system)
	}
	if strings.Contains(string(system), "2026-12-12") {
		t.Error("the system prompt holds today's date; it must stay identical between requests")
	}

	tools, _ := body["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("tools = %d, want 1", len(tools))
	}
	tool, _ := tools[0].(map[string]any)
	if tool["name"] != toolName || tool["strict"] != true {
		t.Errorf("tool name = %v, strict = %v", tool["name"], tool["strict"])
	}
	assertStrictSchema(t, "input_schema", tool["input_schema"])

	messages, _ := body["messages"].([]any)
	if len(messages) != 3 {
		t.Fatalf("messages = %d, want 3", len(messages))
	}
	wantRoles := []string{"user", "assistant", "user"}
	for i, m := range messages {
		if role := dig(m, "role"); role != wantRoles[i] {
			t.Errorf("message %d role = %v, want %s", i, role, wantRoles[i])
		}
	}
	first, _ := json.Marshal(messages[0])
	if strings.Contains(string(first), "app_context") {
		t.Error("the context block is attached to an old message; it belongs on the newest one")
	}
	last, _ := json.Marshal(messages[2])
	for _, want := range []string{"app_context", "2026-12-12", "Saturday", "金沢の旅", "近江町市場", "60000", "2日目を足して"} {
		if !strings.Contains(string(last), want) {
			t.Errorf("the newest message is missing %q: %s", want, last)
		}
	}
}

func TestGenerateRequestWithoutDraft(t *testing.T) {
	g, captured := newTestGenerator(t, http.StatusOK, messageResponse("end_turn", textBlock("ok")))

	if _, err := g.Generate(context.Background(), chatInput(nil, user("旅行したい"))); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	messages, _ := json.Marshal(captured.body["messages"])
	if !strings.Contains(string(messages), "Current draft: none yet") {
		t.Errorf("messages = %s", messages)
	}
}

func TestConfiguredModelIsUsed(t *testing.T) {
	captured := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured.body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, messageResponse("end_turn", textBlock("ok")))
	}))
	t.Cleanup(srv.Close)

	g := NewClaudeGenerator("k", "some-other-model", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
	if _, err := g.Generate(context.Background(), chatInput(nil, user("a"))); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if captured.body["model"] != "some-other-model" {
		t.Errorf("model = %v", captured.body["model"])
	}
}

// assertStrictSchema checks what a strict tool needs from its schema: every
// object closes itself with additionalProperties false and requires all of
// its properties, and no unsupported length or range keyword is used.
func assertStrictSchema(t *testing.T, path string, node any) {
	t.Helper()
	switch v := node.(type) {
	case map[string]any:
		for _, banned := range []string{"minimum", "maximum", "minLength", "maxLength", "maxItems", "minItems", "multipleOf"} {
			if _, ok := v[banned]; ok {
				t.Errorf("%s uses %q, which strict tools do not support", path, banned)
			}
		}
		if v["type"] == "object" {
			if v["additionalProperties"] != false {
				t.Errorf("%s does not set additionalProperties to false", path)
			}
			props, _ := v["properties"].(map[string]any)
			required := map[string]bool{}
			if list, ok := v["required"].([]any); ok {
				for _, name := range list {
					required[name.(string)] = true
				}
			}
			for name := range props {
				if !required[name] {
					t.Errorf("%s does not require %q", path, name)
				}
			}
			if len(required) != len(props) {
				t.Errorf("%s requires %d names but has %d properties", path, len(required), len(props))
			}
		}
		for key, child := range v {
			assertStrictSchema(t, path+"."+key, child)
		}
	case []any:
		for _, child := range v {
			assertStrictSchema(t, path+"[]", child)
		}
	}
}

func dig(node any, keys ...string) any {
	for _, key := range keys {
		m, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		node = m[key]
	}
	return node
}

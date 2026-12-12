package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/miyazi/trip-planner/apps/api/internal/middleware"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
)

// Reading a plan and its activities is open to visitors, but the owner of a
// private plan is recognised only if the token is read on those routes too.
// These tests go through the generated server to pin that down.

const optionalAuthSecret = "optional-auth-secret"

type viewerRecorder struct {
	ogen.UnimplementedHandler
	called bool
	userID uint64
	known  bool
}

func (r *viewerRecorder) record(ctx context.Context) {
	r.called = true
	r.userID, r.known = middleware.UserIDFromContext(ctx)
}

func (r *viewerRecorder) GetPlan(ctx context.Context, _ ogen.GetPlanParams) (ogen.GetPlanRes, error) {
	r.record(ctx)
	return &ogen.ErrorResponse{Code: "NOT_FOUND", Message: "plan not found"}, nil
}

func (r *viewerRecorder) ListPlanActivities(ctx context.Context, _ ogen.ListPlanActivitiesParams) (ogen.ListPlanActivitiesRes, error) {
	r.record(ctx)
	return &ogen.ErrorResponse{Code: "NOT_FOUND", Message: "plan not found"}, nil
}

func signedToken(t *testing.T, secret, subject string, expires time.Time) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   subject,
		ExpiresAt: jwt.NewNumericDate(expires),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func TestOptionalAuthOnPlanReads(t *testing.T) {
	valid := signedToken(t, optionalAuthSecret, "7", time.Now().Add(time.Hour))
	expired := signedToken(t, optionalAuthSecret, "7", time.Now().Add(-time.Hour))
	forged := signedToken(t, "another-secret", "7", time.Now().Add(time.Hour))

	paths := map[string]string{
		"getPlan":            "/api/v1/plans/1",
		"listPlanActivities": "/api/v1/plans/1/activities",
	}
	tests := []struct {
		name       string
		header     string
		wantCalled bool
		wantKnown  bool
		wantUserID uint64
		wantStatus int
	}{
		{name: "valid token identifies the viewer", header: "Bearer " + valid, wantCalled: true, wantKnown: true, wantUserID: 7, wantStatus: http.StatusNotFound},
		{name: "no token is an anonymous viewer", header: "", wantCalled: true, wantKnown: false, wantStatus: http.StatusNotFound},
		{name: "expired token is rejected", header: "Bearer " + expired, wantCalled: false, wantStatus: http.StatusUnauthorized},
		{name: "token signed with another secret is rejected", header: "Bearer " + forged, wantCalled: false, wantStatus: http.StatusUnauthorized},
	}

	for op, path := range paths {
		for _, tt := range tests {
			t.Run(op+"/"+tt.name, func(t *testing.T) {
				rec := &viewerRecorder{}
				srv, err := ogen.NewServer(rec, middleware.NewSecurityHandler(optionalAuthSecret))
				if err != nil {
					t.Fatalf("ogen.NewServer: %v", err)
				}

				req := httptest.NewRequest(http.MethodGet, path, nil)
				if tt.header != "" {
					req.Header.Set("Authorization", tt.header)
				}
				res := httptest.NewRecorder()
				srv.ServeHTTP(res, req)

				if res.Code != tt.wantStatus {
					t.Errorf("status = %d, want %d (%s)", res.Code, tt.wantStatus, res.Body.String())
				}
				if rec.called != tt.wantCalled {
					t.Fatalf("handler called = %v, want %v", rec.called, tt.wantCalled)
				}
				if rec.known != tt.wantKnown || rec.userID != tt.wantUserID {
					t.Errorf("viewer = (%d, %v), want (%d, %v)", rec.userID, rec.known, tt.wantUserID, tt.wantKnown)
				}
			})
		}
	}
}

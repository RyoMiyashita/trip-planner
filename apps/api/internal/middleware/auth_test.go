package middleware

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
)

const testSecret = "test-secret"

func signToken(t *testing.T, method jwt.SigningMethod, key any, claims jwt.Claims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func validClaims(subject string) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Subject:   subject,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
}

func TestHandleBearerAuth(t *testing.T) {
	expired := jwt.RegisteredClaims{
		Subject:   "42",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
	}

	tests := []struct {
		name    string
		token   string
		wantID  uint64
		wantErr bool
	}{
		{"valid token", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), validClaims("42")), 42, false},
		{"missing token", "", 0, true},
		{"garbage", "not-a-jwt", 0, true},
		{"wrong secret", signToken(t, jwt.SigningMethodHS256, []byte("other"), validClaims("42")), 0, true},
		{"expired", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), expired), 0, true},
		{"unsigned", signToken(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims("42")), 0, true},
		{"subject is not a number", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), validClaims("abc")), 0, true},
		{"subject with trailing text", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), validClaims("42abc")), 0, true},
		{"empty subject", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), validClaims("")), 0, true},
		{"zero subject", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), validClaims("0")), 0, true},
	}

	h := NewSecurityHandler(testSecret)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, err := h.HandleBearerAuth(context.Background(), "GetMe", ogen.BearerAuth{Token: tt.token})
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			id, ok := UserIDFromContext(ctx)
			if tt.wantErr {
				if ok {
					t.Errorf("rejected token left user id %d in the context", id)
				}
				return
			}
			if !ok || id != tt.wantID {
				t.Errorf("user id = %d (ok=%v), want %d", id, ok, tt.wantID)
			}
		})
	}
}

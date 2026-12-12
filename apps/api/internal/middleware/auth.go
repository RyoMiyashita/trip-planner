package middleware

import (
	"context"
	"errors"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
)

type contextKey string

const UserIDKey contextKey = "userID"

type SecurityHandler struct {
	jwtSecret []byte
}

func NewSecurityHandler(secret string) *SecurityHandler {
	return &SecurityHandler{jwtSecret: []byte(secret)}
}

func (s *SecurityHandler) HandleBearerAuth(ctx context.Context, operationName ogen.OperationName, t ogen.BearerAuth) (context.Context, error) {
	token := t.GetToken()
	if token == "" {
		return ctx, errors.New("missing token")
	}

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil || !parsed.Valid {
		return ctx, errors.New("invalid token")
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return ctx, errors.New("invalid claims")
	}

	sub, err := claims.GetSubject()
	if err != nil {
		return ctx, err
	}

	userID, err := strconv.ParseUint(sub, 10, 64)
	if err != nil || userID == 0 {
		return ctx, errors.New("invalid subject")
	}
	return context.WithValue(ctx, UserIDKey, userID), nil
}

func UserIDFromContext(ctx context.Context) (uint64, bool) {
	id, ok := ctx.Value(UserIDKey).(uint64)
	return id, ok
}

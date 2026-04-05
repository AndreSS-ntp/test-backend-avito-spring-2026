package middleware

import (
	"context"
	"net/http"
	"strings"

	jwtpkg "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/pkg/jwt"
)

type contextKey string

const (
	ContextUserID contextKey = "user_id"
	ContextRole   contextKey = "role"
)

func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				writeJSON(w, http.StatusUnauthorized, `{"error":{"code":"UNAUTHORIZED","message":"unauthorized"}}`)
				return
			}
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwtpkg.Parse(tokenStr, secret)
			if err != nil {
				writeJSON(w, http.StatusUnauthorized, `{"error":{"code":"UNAUTHORIZED","message":"unauthorized"}}`)
				return
			}
			ctx := context.WithValue(r.Context(), ContextUserID, claims.UserID)
			ctx = context.WithValue(ctx, ContextRole, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserID(r *http.Request) string {
	v, _ := r.Context().Value(ContextUserID).(string)
	return v
}

func GetRole(r *http.Request) string {
	v, _ := r.Context().Value(ContextRole).(string)
	return v
}

func writeJSON(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write([]byte(body)) //nolint:errcheck
}

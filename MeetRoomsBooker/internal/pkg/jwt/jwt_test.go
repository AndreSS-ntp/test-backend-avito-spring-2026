package jwtpkg_test

import (
	"testing"

	"github.com/google/uuid"
	jwtpkg "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/pkg/jwt"
)

func TestIssueAndParse(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	token, err := jwtpkg.Issue(userID, "admin", secret)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := jwtpkg.Parse(token, secret)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.UserID != userID.String() {
		t.Errorf("expected user_id %s, got %s", userID.String(), claims.UserID)
	}
	if claims.Role != "admin" {
		t.Errorf("expected role admin, got %s", claims.Role)
	}
}

func TestParse_InvalidToken(t *testing.T) {
	_, err := jwtpkg.Parse("not-a-token", "secret")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestParse_WrongSecret(t *testing.T) {
	token, _ := jwtpkg.Issue(uuid.New(), "user", "correct-secret")
	_, err := jwtpkg.Parse(token, "wrong-secret")
	if err == nil {
		t.Error("expected error for wrong secret")
	}
}

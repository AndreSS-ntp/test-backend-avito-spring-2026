package app

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/config"
	jwtpkg "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/pkg/jwt"
)

type dummyLoginRequest struct {
	Role string `json:"role"`
}

func (a *App) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dummyLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	var userID uuid.UUID
	switch req.Role {
	case "admin":
		userID = uuid.MustParse(config.DummyAdminUUID)
	case "user":
		userID = uuid.MustParse(config.DummyUserUUID)
	default:
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "role must be admin or user")
		return
	}

	token, err := jwtpkg.Issue(userID, req.Role, a.jwtSecret)
	if err != nil {
		a.log.Error("failed to issue token", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	sendOk(w, http.StatusOK, map[string]string{"token": token})
}

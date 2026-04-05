package app

import (
	"encoding/json"
	"net/http"

	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/room"
)

type createRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

func (a *App) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req createRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if req.Name == "" {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "name is required")
		return
	}

	created, err := a.roomSvc.Create(r.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		a.log.Error("create room", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	sendOk(w, http.StatusCreated, map[string]room.RoomDTO{"room": room.ToDTO(created)})
}

func (a *App) ListRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := a.roomSvc.List(r.Context())
	if err != nil {
		a.log.Error("list rooms", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	dtos := make([]room.RoomDTO, len(rooms))
	for i, rm := range rooms {
		dtos[i] = room.ToDTO(rm)
	}
	sendOk(w, http.StatusOK, map[string][]room.RoomDTO{"rooms": dtos})
}

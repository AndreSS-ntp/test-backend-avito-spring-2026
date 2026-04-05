package app

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/room"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/schedule"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/slot"
)

func (a *App) ListSlots(w http.ResponseWriter, r *http.Request) {
	roomIDStr := r.PathValue("roomId")
	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid roomId")
		return
	}

	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "date query parameter is required")
		return
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "date must be in YYYY-MM-DD format")
		return
	}

	if _, err := a.roomSvc.GetByID(r.Context(), roomID); err != nil {
		if errors.Is(err, room.ErrNotFound) {
			sendError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
			return
		}
		a.log.Error("get room for slots", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	sch, err := a.scheduleSvc.GetByRoomID(r.Context(), roomID)
	if err != nil {
		if errors.Is(err, schedule.ErrNotFound) {
			sendOk(w, http.StatusOK, map[string][]slot.SlotDTO{"slots": {}})
			return
		}
		a.log.Error("get schedule", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	if err := a.slotSvc.EnsureSlotsForDate(r.Context(), sch, date); err != nil {
		a.log.Error("ensure slots", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	slots, err := a.slotSvc.ListAvailable(r.Context(), roomID, date)
	if err != nil {
		a.log.Error("list slots", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	dtos := make([]slot.SlotDTO, len(slots))
	for i, s := range slots {
		dtos[i] = slot.ToDTO(s)
	}
	sendOk(w, http.StatusOK, map[string][]slot.SlotDTO{"slots": dtos})
}

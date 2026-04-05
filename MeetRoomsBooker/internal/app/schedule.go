package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/room"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/schedule"
)

var timeRe = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`)

type createScheduleRequest struct {
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

func (a *App) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	roomIDStr := r.PathValue("roomId")
	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid roomId")
		return
	}

	if _, err := a.roomSvc.GetByID(r.Context(), roomID); err != nil {
		if errors.Is(err, room.ErrNotFound) {
			sendError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
			return
		}
		a.log.Error("get room", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	var req createScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	if len(req.DaysOfWeek) == 0 {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "daysOfWeek is required")
		return
	}
	for _, d := range req.DaysOfWeek {
		if d < 1 || d > 7 {
			sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "daysOfWeek values must be between 1 and 7")
			return
		}
	}

	if !timeRe.MatchString(req.StartTime) {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "startTime must be in HH:MM format")
		return
	}
	if !timeRe.MatchString(req.EndTime) {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "endTime must be in HH:MM format")
		return
	}
	if req.StartTime >= req.EndTime {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "startTime must be before endTime")
		return
	}

	sch := schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: req.DaysOfWeek,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	}

	created, err := a.scheduleSvc.Create(r.Context(), sch)
	if err != nil {
		if errors.Is(err, schedule.ErrAlreadyExists) {
			sendError(w, http.StatusConflict, "SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed")
			return
		}
		a.log.Error("create schedule", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	sendOk(w, http.StatusCreated, map[string]schedule.ScheduleDTO{"schedule": schedule.ToDTO(created)})
}

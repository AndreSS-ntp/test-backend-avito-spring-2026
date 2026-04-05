package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/booking"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/slot"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/pkg/middleware"
)

type createBookingRequest struct {
	SlotID string `json:"slotId"`
}

func (a *App) CreateBooking(w http.ResponseWriter, r *http.Request) {
	userIDStr := middleware.GetUserID(r)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		sendError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req createBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if req.SlotID == "" {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "slotId is required")
		return
	}
	slotID, err := uuid.Parse(req.SlotID)
	if err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid slotId")
		return
	}

	sl, err := a.slotSvc.GetByID(r.Context(), slotID)
	if err != nil {
		if errors.Is(err, slot.ErrNotFound) {
			sendError(w, http.StatusNotFound, "SLOT_NOT_FOUND", "slot not found")
			return
		}
		a.log.Error("get slot", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	b, err := a.bookingSvc.Create(r.Context(), slotID, userID, sl.Start)
	if err != nil {
		switch {
		case errors.Is(err, booking.ErrSlotInPast):
			sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "cannot book a slot in the past")
		case errors.Is(err, booking.ErrAlreadyBooked):
			sendError(w, http.StatusConflict, "SLOT_ALREADY_BOOKED", "slot is already booked")
		default:
			a.log.Error("create booking", "err", err)
			sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	sendOk(w, http.StatusCreated, map[string]booking.BookingDTO{"booking": booking.ToDTO(b)})
}

func (a *App) ListBookings(w http.ResponseWriter, r *http.Request) {
	page, pageSize := parsePagination(r)

	bookings, total, err := a.bookingSvc.ListAll(r.Context(), page, pageSize)
	if err != nil {
		a.log.Error("list bookings", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	dtos := make([]booking.BookingDTO, len(bookings))
	for i, b := range bookings {
		dtos[i] = booking.ToDTO(b)
	}

	sendOk(w, http.StatusOK, map[string]any{
		"bookings": dtos,
		"pagination": map[string]int{
			"page":     page,
			"pageSize": pageSize,
			"total":    total,
		},
	})
}

func (a *App) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	userIDStr := middleware.GetUserID(r)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		sendError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	bookings, err := a.bookingSvc.ListByUser(r.Context(), userID)
	if err != nil {
		a.log.Error("list my bookings", "err", err)
		sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	dtos := make([]booking.BookingDTO, len(bookings))
	for i, b := range bookings {
		dtos[i] = booking.ToDTO(b)
	}
	sendOk(w, http.StatusOK, map[string][]booking.BookingDTO{"bookings": dtos})
}

func (a *App) CancelBooking(w http.ResponseWriter, r *http.Request) {
	userIDStr := middleware.GetUserID(r)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		sendError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	bookingIDStr := r.PathValue("bookingId")
	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid bookingId")
		return
	}

	b, err := a.bookingSvc.Cancel(r.Context(), bookingID, userID)
	if err != nil {
		switch {
		case errors.Is(err, booking.ErrNotFound):
			sendError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", "booking not found")
		case errors.Is(err, booking.ErrForbidden):
			sendError(w, http.StatusForbidden, "FORBIDDEN", "cannot cancel another user's booking")
		default:
			a.log.Error("cancel booking", "err", err)
			sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	sendOk(w, http.StatusOK, map[string]booking.BookingDTO{"booking": booking.ToDTO(b)})
}

func parsePagination(r *http.Request) (page, pageSize int) {
	page = 1
	pageSize = 20

	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v >= 1 {
			page = v
		}
	}
	if ps := r.URL.Query().Get("pageSize"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v >= 1 {
			pageSize = v
		}
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return
}

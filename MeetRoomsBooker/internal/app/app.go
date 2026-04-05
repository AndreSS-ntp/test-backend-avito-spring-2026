package app

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/pkg/middleware"
	bookingservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/booking"
	roomservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/room"
	scheduleservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/schedule"
	slotservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/slot"
)

type App struct {
	roomSvc     *roomservice.Service
	scheduleSvc *scheduleservice.Service
	slotSvc     *slotservice.Service
	bookingSvc  *bookingservice.Service
	jwtSecret   string
	log         *slog.Logger
}

func New(
	roomSvc *roomservice.Service,
	scheduleSvc *scheduleservice.Service,
	slotSvc *slotservice.Service,
	bookingSvc *bookingservice.Service,
	jwtSecret string,
	log *slog.Logger,
) *App {
	return &App{
		roomSvc:     roomSvc,
		scheduleSvc: scheduleSvc,
		slotSvc:     slotSvc,
		bookingSvc:  bookingSvc,
		jwtSecret:   jwtSecret,
		log:         log,
	}
}

func (a *App) Routes() *http.ServeMux {
	mux := http.NewServeMux()

	authMw := middleware.Auth(a.jwtSecret)
	adminOnly := func(h http.HandlerFunc) http.Handler {
		return authMw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if middleware.GetRole(r) != "admin" {
				sendError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
				return
			}
			h(w, r)
		}))
	}
	userOnly := func(h http.HandlerFunc) http.Handler {
		return authMw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if middleware.GetRole(r) != "user" {
				sendError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
				return
			}
			h(w, r)
		}))
	}
	anyRole := func(h http.HandlerFunc) http.Handler {
		return authMw(http.HandlerFunc(h))
	}

	// Public
	mux.HandleFunc("GET /_info", a.Info)
	mux.HandleFunc("POST /dummyLogin", a.DummyLogin)

	// Rooms
	mux.Handle("GET /rooms/list", anyRole(a.ListRooms))
	mux.Handle("POST /rooms/create", adminOnly(a.CreateRoom))

	// Schedules
	mux.Handle("POST /rooms/{roomId}/schedule/create", adminOnly(a.CreateSchedule))

	// Slots
	mux.Handle("GET /rooms/{roomId}/slots/list", anyRole(a.ListSlots))

	// Bookings
	mux.Handle("POST /bookings/create", userOnly(a.CreateBooking))
	mux.Handle("GET /bookings/list", adminOnly(a.ListBookings))
	mux.Handle("GET /bookings/my", userOnly(a.ListMyBookings))
	mux.Handle("POST /bookings/{bookingId}/cancel", userOnly(a.CancelBooking))

	return mux
}

func sendOk(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload) //nolint:errcheck
}

func sendError(w http.ResponseWriter, code int, errCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]any{ //nolint:errcheck
		"error": map[string]string{
			"code":    errCode,
			"message": message,
		},
	})
}

func (a *App) Info(w http.ResponseWriter, r *http.Request) {
	sendOk(w, http.StatusOK, map[string]string{"status": "ok"})
}

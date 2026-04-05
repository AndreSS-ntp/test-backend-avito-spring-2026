package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/app"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/booking"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/room"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/schedule"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/slot"
	jwtpkg "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/pkg/jwt"
	bookingservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/booking"
	roomservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/room"
	scheduleservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/schedule"
	slotservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/slot"
	"log/slog"
	"os"
)

const testSecret = "test-secret"

type mockRoomRepo struct {
	rooms map[uuid.UUID]room.Room
}

func newMockRoomRepo() *mockRoomRepo {
	return &mockRoomRepo{rooms: make(map[uuid.UUID]room.Room)}
}
func (m *mockRoomRepo) Create(_ context.Context, r room.Room) (room.Room, error) {
	m.rooms[r.ID] = r
	return r, nil
}
func (m *mockRoomRepo) List(_ context.Context) ([]room.Room, error) {
	out := make([]room.Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		out = append(out, r)
	}
	return out, nil
}
func (m *mockRoomRepo) GetByID(_ context.Context, id uuid.UUID) (room.Room, error) {
	r, ok := m.rooms[id]
	if !ok {
		return room.Room{}, room.ErrNotFound
	}
	return r, nil
}

type mockScheduleRepo struct {
	schedules map[uuid.UUID]schedule.Schedule
}

func newMockScheduleRepo() *mockScheduleRepo {
	return &mockScheduleRepo{schedules: make(map[uuid.UUID]schedule.Schedule)}
}
func (m *mockScheduleRepo) Create(_ context.Context, s schedule.Schedule) (schedule.Schedule, error) {
	if _, exists := m.schedules[s.RoomID]; exists {
		return schedule.Schedule{}, schedule.ErrAlreadyExists
	}
	m.schedules[s.RoomID] = s
	return s, nil
}
func (m *mockScheduleRepo) GetByRoomID(_ context.Context, roomID uuid.UUID) (schedule.Schedule, error) {
	s, ok := m.schedules[roomID]
	if !ok {
		return schedule.Schedule{}, schedule.ErrNotFound
	}
	return s, nil
}

type mockSlotRepo struct {
	slots    map[uuid.UUID]slot.Slot
	upserted []slot.Slot
}

func newMockSlotRepo() *mockSlotRepo {
	return &mockSlotRepo{slots: make(map[uuid.UUID]slot.Slot)}
}
func (m *mockSlotRepo) UpsertMany(_ context.Context, slots []slot.Slot) error {
	for _, s := range slots {
		m.slots[s.ID] = s
		m.upserted = append(m.upserted, s)
	}
	return nil
}
func (m *mockSlotRepo) ListAvailableByRoomAndDate(_ context.Context, roomID uuid.UUID, date time.Time) ([]slot.Slot, error) {
	y, mo, d := date.UTC().Date()
	dayStart := time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)
	var out []slot.Slot
	for _, s := range m.slots {
		if s.RoomID == roomID && !s.Start.Before(dayStart) && s.Start.Before(dayEnd) {
			out = append(out, s)
		}
	}
	return out, nil
}
func (m *mockSlotRepo) GetByID(_ context.Context, id uuid.UUID) (slot.Slot, error) {
	s, ok := m.slots[id]
	if !ok {
		return slot.Slot{}, slot.ErrNotFound
	}
	return s, nil
}

type mockBookingRepo struct {
	bookings map[uuid.UUID]booking.Booking
}

func newMockBookingRepo() *mockBookingRepo {
	return &mockBookingRepo{bookings: make(map[uuid.UUID]booking.Booking)}
}
func (m *mockBookingRepo) Create(_ context.Context, b booking.Booking) (booking.Booking, error) {
	m.bookings[b.ID] = b
	return b, nil
}
func (m *mockBookingRepo) GetByID(_ context.Context, id uuid.UUID) (booking.Booking, error) {
	b, ok := m.bookings[id]
	if !ok {
		return booking.Booking{}, booking.ErrNotFound
	}
	return b, nil
}
func (m *mockBookingRepo) UpdateStatus(_ context.Context, id uuid.UUID, status string) (booking.Booking, error) {
	b, ok := m.bookings[id]
	if !ok {
		return booking.Booking{}, booking.ErrNotFound
	}
	b.Status = status
	m.bookings[id] = b
	return b, nil
}
func (m *mockBookingRepo) ListAll(_ context.Context, offset, limit int) ([]booking.Booking, int, error) {
	out := make([]booking.Booking, 0)
	for _, b := range m.bookings {
		out = append(out, b)
	}
	return out, len(out), nil
}
func (m *mockBookingRepo) ListByUser(_ context.Context, userID uuid.UUID) ([]booking.Booking, error) {
	var out []booking.Booking
	for _, b := range m.bookings {
		if b.UserID == userID {
			out = append(out, b)
		}
	}
	return out, nil
}

func buildApp(t *testing.T) (*app.App, *mockRoomRepo, *mockScheduleRepo, *mockSlotRepo, *mockBookingRepo) {
	t.Helper()
	rr := newMockRoomRepo()
	sr := newMockScheduleRepo()
	slr := newMockSlotRepo()
	br := newMockBookingRepo()

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	a := app.New(
		roomservice.New(rr),
		scheduleservice.New(sr),
		slotservice.New(slr),
		bookingservice.New(br),
		testSecret,
		log,
	)
	return a, rr, sr, slr, br
}

func adminToken(t *testing.T) string {
	t.Helper()
	tok, err := jwtpkg.Issue(uuid.MustParse("11111111-1111-1111-1111-111111111111"), "admin", testSecret)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func userToken(t *testing.T) string {
	t.Helper()
	tok, err := jwtpkg.Issue(uuid.MustParse("22222222-2222-2222-2222-222222222222"), "user", testSecret)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func do(t *testing.T, handler http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w
}

func decodeJSON(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	json.NewDecoder(w.Body).Decode(&m)
	return m
}

func TestInfo(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodGet, "/_info", "", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestDummyLogin_Admin(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost, "/dummyLogin", "", map[string]string{"role": "admin"})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeJSON(t, w)
	if resp["token"] == nil {
		t.Error("expected token in response")
	}
}

func TestDummyLogin_User(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost, "/dummyLogin", "", map[string]string{"role": "user"})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestDummyLogin_InvalidRole(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost, "/dummyLogin", "", map[string]string{"role": "superadmin"})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestDummyLogin_Unauthorized_WithoutToken(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodGet, "/rooms/list", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestCreateRoom_Success(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost, "/rooms/create", adminToken(t), map[string]any{
		"name":     "Meeting Room A",
		"capacity": 8,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeJSON(t, w)
	rm, _ := resp["room"].(map[string]any)
	if rm["id"] == nil {
		t.Error("expected room id in response")
	}
}

func TestCreateRoom_Forbidden_ForUser(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost, "/rooms/create", userToken(t), map[string]any{"name": "Room"})
	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

func TestCreateRoom_MissingName(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost, "/rooms/create", adminToken(t), map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestListRooms(t *testing.T) {
	a, rr, _, _, _ := buildApp(t)
	rr.rooms[uuid.New()] = room.Room{ID: uuid.New(), Name: "Room X"}

	w := do(t, a.Routes(), http.MethodGet, "/rooms/list", adminToken(t), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	resp := decodeJSON(t, w)
	rooms, _ := resp["rooms"].([]any)
	if len(rooms) == 0 {
		t.Error("expected at least one room")
	}
}

func TestCreateSchedule_RoomNotFound(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost,
		"/rooms/"+uuid.New().String()+"/schedule/create",
		adminToken(t),
		map[string]any{"daysOfWeek": []int{1}, "startTime": "09:00", "endTime": "10:00"},
	)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestCreateSchedule_InvalidDaysOfWeek(t *testing.T) {
	a, rr, _, _, _ := buildApp(t)
	rid := uuid.New()
	rr.rooms[rid] = room.Room{ID: rid, Name: "R"}

	w := do(t, a.Routes(), http.MethodPost,
		"/rooms/"+rid.String()+"/schedule/create",
		adminToken(t),
		map[string]any{"daysOfWeek": []int{0, 8}, "startTime": "09:00", "endTime": "10:00"},
	)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateSchedule_Success(t *testing.T) {
	a, rr, _, _, _ := buildApp(t)
	rid := uuid.New()
	rr.rooms[rid] = room.Room{ID: rid, Name: "R"}

	w := do(t, a.Routes(), http.MethodPost,
		"/rooms/"+rid.String()+"/schedule/create",
		adminToken(t),
		map[string]any{"daysOfWeek": []int{1, 2, 3, 4, 5}, "startTime": "09:00", "endTime": "17:00"},
	)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateSchedule_AlreadyExists(t *testing.T) {
	a, rr, sr, _, _ := buildApp(t)
	rid := uuid.New()
	rr.rooms[rid] = room.Room{ID: rid, Name: "R"}
	sr.schedules[rid] = schedule.Schedule{ID: uuid.New(), RoomID: rid, DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"}

	w := do(t, a.Routes(), http.MethodPost,
		"/rooms/"+rid.String()+"/schedule/create",
		adminToken(t),
		map[string]any{"daysOfWeek": []int{1}, "startTime": "09:00", "endTime": "10:00"},
	)
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestListSlots_NoSchedule(t *testing.T) {
	a, rr, _, _, _ := buildApp(t)
	rid := uuid.New()
	rr.rooms[rid] = room.Room{ID: rid, Name: "R"}

	w := do(t, a.Routes(), http.MethodGet,
		"/rooms/"+rid.String()+"/slots/list?date=2025-01-06",
		userToken(t), nil,
	)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	resp := decodeJSON(t, w)
	slots, _ := resp["slots"].([]any)
	if len(slots) != 0 {
		t.Errorf("expected empty slots, got %d", len(slots))
	}
}

func TestListSlots_MissingDate(t *testing.T) {
	a, rr, _, _, _ := buildApp(t)
	rid := uuid.New()
	rr.rooms[rid] = room.Room{ID: rid, Name: "R"}

	w := do(t, a.Routes(), http.MethodGet,
		"/rooms/"+rid.String()+"/slots/list",
		userToken(t), nil,
	)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateBooking_SlotNotFound(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost, "/bookings/create", userToken(t), map[string]any{
		"slotId": uuid.New().String(),
	})
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestCreateBooking_Success(t *testing.T) {
	a, _, _, slr, _ := buildApp(t)
	futureSlot := slot.Slot{
		ID:     uuid.New(),
		RoomID: uuid.New(),
		Start:  time.Now().UTC().Add(2 * time.Hour),
		End:    time.Now().UTC().Add(150 * time.Minute),
	}
	slr.slots[futureSlot.ID] = futureSlot

	w := do(t, a.Routes(), http.MethodPost, "/bookings/create", userToken(t), map[string]any{
		"slotId": futureSlot.ID.String(),
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeJSON(t, w)
	bk, _ := resp["booking"].(map[string]any)
	if bk["status"] != "active" {
		t.Errorf("expected status active, got %v", bk["status"])
	}
}

func TestCreateBooking_PastSlot(t *testing.T) {
	a, _, _, slr, _ := buildApp(t)
	pastSlot := slot.Slot{
		ID:     uuid.New(),
		RoomID: uuid.New(),
		Start:  time.Now().UTC().Add(-2 * time.Hour),
		End:    time.Now().UTC().Add(-90 * time.Minute),
	}
	slr.slots[pastSlot.ID] = pastSlot

	w := do(t, a.Routes(), http.MethodPost, "/bookings/create", userToken(t), map[string]any{
		"slotId": pastSlot.ID.String(),
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCancelBooking_NotFound(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodPost,
		"/bookings/"+uuid.New().String()+"/cancel",
		userToken(t), nil,
	)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestCancelBooking_Success(t *testing.T) {
	a, _, _, _, br := buildApp(t)
	userID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	b := booking.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: userID,
		Status: booking.StatusActive,
	}
	br.bookings[b.ID] = b

	w := do(t, a.Routes(), http.MethodPost,
		"/bookings/"+b.ID.String()+"/cancel",
		userToken(t), nil,
	)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeJSON(t, w)
	bk, _ := resp["booking"].(map[string]any)
	if bk["status"] != "cancelled" {
		t.Errorf("expected cancelled, got %v", bk["status"])
	}
}

func TestListBookings_AdminOnly(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodGet, "/bookings/list", userToken(t), nil)
	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

func TestListBookings_Admin(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodGet, "/bookings/list", adminToken(t), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestListMyBookings_UserOnly(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodGet, "/bookings/my", adminToken(t), nil)
	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

func TestListMyBookings_User(t *testing.T) {
	a, _, _, _, _ := buildApp(t)
	w := do(t, a.Routes(), http.MethodGet, "/bookings/my", userToken(t), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

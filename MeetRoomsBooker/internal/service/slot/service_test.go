package slotservice

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/schedule"
)

func TestGenerateSlotsForDate_WeekdayMatch(t *testing.T) {
	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	sch := schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 2, 3}, // Mon, Tue, Wed
		StartTime:  "09:00",
		EndTime:    "11:00",
	}

	slots := GenerateSlotsForDate(sch, date)

	if len(slots) != 4 {
		t.Fatalf("expected 4 slots, got %d", len(slots))
	}

	if !slots[0].Start.Equal(time.Date(2024, 6, 10, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("expected start 09:00, got %v", slots[0].Start)
	}
	if !slots[0].End.Equal(time.Date(2024, 6, 10, 9, 30, 0, 0, time.UTC)) {
		t.Errorf("expected end 09:30, got %v", slots[0].End)
	}

	if !slots[3].Start.Equal(time.Date(2024, 6, 10, 10, 30, 0, 0, time.UTC)) {
		t.Errorf("expected last slot start 10:30, got %v", slots[3].Start)
	}
}

func TestGenerateSlotsForDate_WeekdayNoMatch(t *testing.T) {
	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	sch := schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{3},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}

	slots := GenerateSlotsForDate(sch, date)
	if len(slots) != 0 {
		t.Fatalf("expected 0 slots, got %d", len(slots))
	}
}

func TestGenerateSlotsForDate_Sunday(t *testing.T) {
	roomID := uuid.New()
	date := time.Date(2024, 6, 16, 0, 0, 0, 0, time.UTC)

	sch := schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{7},
		StartTime:  "10:00",
		EndTime:    "10:30",
	}

	slots := GenerateSlotsForDate(sch, date)
	if len(slots) != 1 {
		t.Fatalf("expected 1 slot for Sunday, got %d", len(slots))
	}
}

func TestGenerateSlotsForDate_ExactHalfHour(t *testing.T) {
	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	sch := schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "09:30",
	}

	slots := GenerateSlotsForDate(sch, date)
	if len(slots) != 1 {
		t.Fatalf("expected 1 slot, got %d", len(slots))
	}
}

func TestGenerateSlotsForDate_LessThanHalfHour(t *testing.T) {
	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	sch := schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "09:15",
	}

	slots := GenerateSlotsForDate(sch, date)
	if len(slots) != 0 {
		t.Fatalf("expected 0 slots for <30min window, got %d", len(slots))
	}
}

func TestGenerateSlotsForDate_DeterministicUUIDs(t *testing.T) {
	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	sch := schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}

	slots1 := GenerateSlotsForDate(sch, date)
	slots2 := GenerateSlotsForDate(sch, date)

	for i := range slots1 {
		if slots1[i].ID != slots2[i].ID {
			t.Errorf("slot UUIDs are not deterministic at index %d", i)
		}
	}
}

func TestGenerateSlotsForDate_RoomIDInUUID(t *testing.T) {
	roomA := uuid.New()
	roomB := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	schA := schedule.Schedule{RoomID: roomA, DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "09:30"}
	schB := schedule.Schedule{RoomID: roomB, DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "09:30"}

	slotsA := GenerateSlotsForDate(schA, date)
	slotsB := GenerateSlotsForDate(schB, date)

	if slotsA[0].ID == slotsB[0].ID {
		t.Error("different rooms should produce different slot UUIDs")
	}
}

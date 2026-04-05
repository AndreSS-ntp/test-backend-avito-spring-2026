package booking_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/booking"
)

func TestToDTO(t *testing.T) {
	now := time.Now().UTC()
	b := booking.Booking{
		ID:        uuid.New(),
		SlotID:    uuid.New(),
		UserID:    uuid.New(),
		Status:    booking.StatusActive,
		CreatedAt: &now,
	}
	dto := booking.ToDTO(b)

	if dto.ID != b.ID.String() {
		t.Errorf("ID mismatch")
	}
	if dto.Status != booking.StatusActive {
		t.Errorf("expected active, got %s", dto.Status)
	}
	if dto.CreatedAt == nil {
		t.Error("expected non-nil createdAt")
	}
}

func TestToDTO_NilCreatedAt(t *testing.T) {
	b := booking.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: uuid.New(),
		Status: booking.StatusCancelled,
	}
	dto := booking.ToDTO(b)
	if dto.CreatedAt != nil {
		t.Error("expected nil createdAt")
	}
}

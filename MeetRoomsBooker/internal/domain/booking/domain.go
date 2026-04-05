package booking

import (
	"time"

	"github.com/google/uuid"
)

const (
	StatusActive    = "active"
	StatusCancelled = "cancelled"
)

type Booking struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserID         uuid.UUID
	Status         string
	ConferenceLink *string
	CreatedAt      *time.Time
}

type BookingDTO struct {
	ID             string  `json:"id"`
	SlotID         string  `json:"slotId"`
	UserID         string  `json:"userId"`
	Status         string  `json:"status"`
	ConferenceLink *string `json:"conferenceLink"`
	CreatedAt      *string `json:"createdAt"`
}

func ToDTO(b Booking) BookingDTO {
	dto := BookingDTO{
		ID:             b.ID.String(),
		SlotID:         b.SlotID.String(),
		UserID:         b.UserID.String(),
		Status:         b.Status,
		ConferenceLink: b.ConferenceLink,
	}
	if b.CreatedAt != nil {
		s := b.CreatedAt.UTC().Format(time.RFC3339)
		dto.CreatedAt = &s
	}
	return dto
}

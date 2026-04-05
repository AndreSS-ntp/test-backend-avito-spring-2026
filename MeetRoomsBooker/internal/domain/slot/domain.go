package slot

import (
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Start  time.Time
	End    time.Time
}

type SlotDTO struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

func ToDTO(s Slot) SlotDTO {
	return SlotDTO{
		ID:     s.ID.String(),
		RoomID: s.RoomID.String(),
		Start:  s.Start.UTC().Format(time.RFC3339),
		End:    s.End.UTC().Format(time.RFC3339),
	}
}

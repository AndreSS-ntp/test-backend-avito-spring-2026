package room

import (
	"time"

	"github.com/google/uuid"
)

type Room struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Capacity    *int
	CreatedAt   *time.Time
}

type RoomDTO struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
	CreatedAt   *string `json:"createdAt"`
}

func ToDTO(r Room) RoomDTO {
	dto := RoomDTO{
		ID:          r.ID.String(),
		Name:        r.Name,
		Description: r.Description,
		Capacity:    r.Capacity,
	}
	if r.CreatedAt != nil {
		s := r.CreatedAt.UTC().Format(time.RFC3339)
		dto.CreatedAt = &s
	}
	return dto
}

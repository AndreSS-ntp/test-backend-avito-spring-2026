package roomservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/room"
)

type Repository interface {
	Create(ctx context.Context, r room.Room) (room.Room, error)
	List(ctx context.Context) ([]room.Room, error)
	GetByID(ctx context.Context, id uuid.UUID) (room.Room, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, name string, description *string, capacity *int) (room.Room, error) {
	r := room.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
	}
	return s.repo.Create(ctx, r)
}

func (s *Service) List(ctx context.Context) ([]room.Room, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (room.Room, error) {
	return s.repo.GetByID(ctx, id)
}

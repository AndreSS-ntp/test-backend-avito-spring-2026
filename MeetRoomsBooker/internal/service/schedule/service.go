package scheduleservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/schedule"
)

type Repository interface {
	Create(ctx context.Context, s schedule.Schedule) (schedule.Schedule, error)
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (schedule.Schedule, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, sch schedule.Schedule) (schedule.Schedule, error) {
	return s.repo.Create(ctx, sch)
}

func (s *Service) GetByRoomID(ctx context.Context, roomID uuid.UUID) (schedule.Schedule, error) {
	return s.repo.GetByRoomID(ctx, roomID)
}

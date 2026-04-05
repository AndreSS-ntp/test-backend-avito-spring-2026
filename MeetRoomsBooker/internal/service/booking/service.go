package bookingservice

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/booking"
)

type Repository interface {
	Create(ctx context.Context, b booking.Booking) (booking.Booking, error)
	GetByID(ctx context.Context, id uuid.UUID) (booking.Booking, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) (booking.Booking, error)
	ListAll(ctx context.Context, offset, limit int) ([]booking.Booking, int, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]booking.Booking, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, slotID, userID uuid.UUID, slotStart time.Time) (booking.Booking, error) {
	if slotStart.UTC().Before(time.Now().UTC()) {
		return booking.Booking{}, booking.ErrSlotInPast
	}
	b := booking.Booking{
		ID:     uuid.New(),
		SlotID: slotID,
		UserID: userID,
		Status: booking.StatusActive,
	}
	return s.repo.Create(ctx, b)
}

func (s *Service) Cancel(ctx context.Context, bookingID, userID uuid.UUID) (booking.Booking, error) {
	b, err := s.repo.GetByID(ctx, bookingID)
	if err != nil {
		return booking.Booking{}, err
	}
	if b.UserID != userID {
		return booking.Booking{}, booking.ErrForbidden
	}
	if b.Status == booking.StatusCancelled {
		return b, nil
	}
	return s.repo.UpdateStatus(ctx, bookingID, booking.StatusCancelled)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (booking.Booking, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListAll(ctx context.Context, page, pageSize int) ([]booking.Booking, int, error) {
	offset := (page - 1) * pageSize
	return s.repo.ListAll(ctx, offset, pageSize)
}

func (s *Service) ListByUser(ctx context.Context, userID uuid.UUID) ([]booking.Booking, error) {
	return s.repo.ListByUser(ctx, userID)
}

package bookingservice

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/booking"
)

type mockRepo struct {
	bookings map[uuid.UUID]booking.Booking
	createFn func(ctx context.Context, b booking.Booking) (booking.Booking, error)
}

func newMockRepo() *mockRepo {
	return &mockRepo{bookings: make(map[uuid.UUID]booking.Booking)}
}

func (m *mockRepo) Create(ctx context.Context, b booking.Booking) (booking.Booking, error) {
	if m.createFn != nil {
		return m.createFn(ctx, b)
	}
	m.bookings[b.ID] = b
	return b, nil
}

func (m *mockRepo) GetByID(ctx context.Context, id uuid.UUID) (booking.Booking, error) {
	b, ok := m.bookings[id]
	if !ok {
		return booking.Booking{}, booking.ErrNotFound
	}
	return b, nil
}

func (m *mockRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (booking.Booking, error) {
	b, ok := m.bookings[id]
	if !ok {
		return booking.Booking{}, booking.ErrNotFound
	}
	b.Status = status
	m.bookings[id] = b
	return b, nil
}

func (m *mockRepo) ListAll(ctx context.Context, offset, limit int) ([]booking.Booking, int, error) {
	return nil, 0, nil
}

func (m *mockRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]booking.Booking, error) {
	return nil, nil
}

func TestCreate_SlotInPast(t *testing.T) {
	svc := New(newMockRepo())
	pastTime := time.Now().UTC().Add(-time.Hour)

	_, err := svc.Create(context.Background(), uuid.New(), uuid.New(), pastTime)
	if !errors.Is(err, booking.ErrSlotInPast) {
		t.Errorf("expected ErrSlotInPast, got %v", err)
	}
}

func TestCreate_SlotInFuture(t *testing.T) {
	svc := New(newMockRepo())
	futureTime := time.Now().UTC().Add(time.Hour)

	b, err := svc.Create(context.Background(), uuid.New(), uuid.New(), futureTime)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.Status != booking.StatusActive {
		t.Errorf("expected status active, got %s", b.Status)
	}
}

func TestCreate_RepoReturnsAlreadyBooked(t *testing.T) {
	repo := newMockRepo()
	repo.createFn = func(_ context.Context, _ booking.Booking) (booking.Booking, error) {
		return booking.Booking{}, booking.ErrAlreadyBooked
	}
	svc := New(repo)

	_, err := svc.Create(context.Background(), uuid.New(), uuid.New(), time.Now().UTC().Add(time.Hour))
	if !errors.Is(err, booking.ErrAlreadyBooked) {
		t.Errorf("expected ErrAlreadyBooked, got %v", err)
	}
}

func TestCancel_NotFound(t *testing.T) {
	svc := New(newMockRepo())

	_, err := svc.Cancel(context.Background(), uuid.New(), uuid.New())
	if !errors.Is(err, booking.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCancel_Forbidden(t *testing.T) {
	repo := newMockRepo()
	ownerID := uuid.New()
	otherID := uuid.New()
	b := booking.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: ownerID,
		Status: booking.StatusActive,
	}
	repo.bookings[b.ID] = b

	svc := New(repo)
	_, err := svc.Cancel(context.Background(), b.ID, otherID)
	if !errors.Is(err, booking.ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestCancel_Success(t *testing.T) {
	repo := newMockRepo()
	userID := uuid.New()
	b := booking.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: userID,
		Status: booking.StatusActive,
	}
	repo.bookings[b.ID] = b

	svc := New(repo)
	result, err := svc.Cancel(context.Background(), b.ID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != booking.StatusCancelled {
		t.Errorf("expected status cancelled, got %s", result.Status)
	}
}

func TestCancel_Idempotent(t *testing.T) {
	repo := newMockRepo()
	userID := uuid.New()
	b := booking.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: userID,
		Status: booking.StatusCancelled,
	}
	repo.bookings[b.ID] = b

	svc := New(repo)
	result, err := svc.Cancel(context.Background(), b.ID, userID)
	if err != nil {
		t.Fatalf("unexpected error on idempotent cancel: %v", err)
	}
	if result.Status != booking.StatusCancelled {
		t.Errorf("expected status cancelled, got %s", result.Status)
	}
}

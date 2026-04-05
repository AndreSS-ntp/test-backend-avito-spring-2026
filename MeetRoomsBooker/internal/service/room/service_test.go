package roomservice

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/room"
)

type mockRepo struct {
	rooms  map[uuid.UUID]room.Room
	listFn func() ([]room.Room, error)
}

func newMockRepo() *mockRepo {
	return &mockRepo{rooms: make(map[uuid.UUID]room.Room)}
}

func (m *mockRepo) Create(_ context.Context, r room.Room) (room.Room, error) {
	m.rooms[r.ID] = r
	return r, nil
}

func (m *mockRepo) List(_ context.Context) ([]room.Room, error) {
	if m.listFn != nil {
		return m.listFn()
	}
	out := make([]room.Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		out = append(out, r)
	}
	return out, nil
}

func (m *mockRepo) GetByID(_ context.Context, id uuid.UUID) (room.Room, error) {
	r, ok := m.rooms[id]
	if !ok {
		return room.Room{}, room.ErrNotFound
	}
	return r, nil
}

func TestCreate_SetsID(t *testing.T) {
	svc := New(newMockRepo())
	desc := "a quiet room"
	cap := 10

	r, err := svc.Create(context.Background(), "Room 1", &desc, &cap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.ID == uuid.Nil {
		t.Error("expected non-nil UUID")
	}
	if r.Name != "Room 1" {
		t.Errorf("expected name 'Room 1', got %q", r.Name)
	}
	if r.Description == nil || *r.Description != desc {
		t.Errorf("expected description %q", desc)
	}
	if r.Capacity == nil || *r.Capacity != cap {
		t.Errorf("expected capacity %d", cap)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := New(newMockRepo())
	_, err := svc.GetByID(context.Background(), uuid.New())
	if !errors.Is(err, room.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestList_Empty(t *testing.T) {
	svc := New(newMockRepo())
	rooms, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rooms) != 0 {
		t.Errorf("expected empty list, got %d items", len(rooms))
	}
}

func TestList_AfterCreate(t *testing.T) {
	svc := New(newMockRepo())
	if _, err := svc.Create(context.Background(), "Room A", nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(context.Background(), "Room B", nil, nil); err != nil {
		t.Fatal(err)
	}

	rooms, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rooms) != 2 {
		t.Errorf("expected 2 rooms, got %d", len(rooms))
	}
}

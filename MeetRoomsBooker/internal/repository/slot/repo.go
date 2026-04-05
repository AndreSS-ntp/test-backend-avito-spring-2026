package slotrepo

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/slot"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DataManager struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *DataManager {
	return &DataManager{pool: pool}
}

func (d *DataManager) UpsertMany(ctx context.Context, slots []slot.Slot) error {
	if len(slots) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, s := range slots {
		batch.Queue(
			`INSERT INTO slots (id, room_id, start_time, end_time)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (room_id, start_time) DO NOTHING`,
			s.ID, s.RoomID, s.Start, s.End,
		)
	}
	br := d.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range slots {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	return nil
}

func (d *DataManager) ListAvailableByRoomAndDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slot.Slot, error) {
	y, m, dy := date.UTC().Date()
	dayStart := time.Date(y, m, dy, 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	rows, err := d.pool.Query(ctx,
		`SELECT s.id, s.room_id, s.start_time, s.end_time
		 FROM slots s
		 WHERE s.room_id = $1
		   AND s.start_time >= $2
		   AND s.start_time < $3
		   AND NOT EXISTS (
		       SELECT 1 FROM bookings b
		       WHERE b.slot_id = s.id AND b.status = 'active'
		   )
		 ORDER BY s.start_time`,
		roomID, dayStart, dayEnd,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []slot.Slot
	for rows.Next() {
		var sl slot.Slot
		if err := rows.Scan(&sl.ID, &sl.RoomID, &sl.Start, &sl.End); err != nil {
			return nil, err
		}
		slots = append(slots, sl)
	}
	if slots == nil {
		slots = []slot.Slot{}
	}
	return slots, rows.Err()
}

func (d *DataManager) GetByID(ctx context.Context, id uuid.UUID) (slot.Slot, error) {
	var s slot.Slot
	err := d.pool.QueryRow(ctx,
		`SELECT id, room_id, start_time, end_time FROM slots WHERE id = $1`,
		id,
	).Scan(&s.ID, &s.RoomID, &s.Start, &s.End)
	if errors.Is(err, pgx.ErrNoRows) {
		return slot.Slot{}, slot.ErrNotFound
	}
	if err != nil {
		return slot.Slot{}, err
	}
	return s, nil
}

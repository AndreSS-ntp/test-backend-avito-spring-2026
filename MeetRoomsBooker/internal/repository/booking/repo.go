package bookingrepo

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/booking"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DataManager struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *DataManager {
	return &DataManager{pool: pool}
}

func (d *DataManager) Create(ctx context.Context, b booking.Booking) (booking.Booking, error) {
	var out booking.Booking
	err := d.pool.QueryRow(ctx,
		`INSERT INTO bookings (id, slot_id, user_id, status)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, slot_id, user_id, status, conference_link, created_at`,
		b.ID, b.SlotID, b.UserID, b.Status,
	).Scan(&out.ID, &out.SlotID, &out.UserID, &out.Status, &out.ConferenceLink, &out.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return booking.Booking{}, booking.ErrAlreadyBooked
		}
		return booking.Booking{}, err
	}
	return out, nil
}

func (d *DataManager) GetByID(ctx context.Context, id uuid.UUID) (booking.Booking, error) {
	var b booking.Booking
	err := d.pool.QueryRow(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings WHERE id = $1`,
		id,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return booking.Booking{}, booking.ErrNotFound
	}
	if err != nil {
		return booking.Booking{}, err
	}
	return b, nil
}

func (d *DataManager) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (booking.Booking, error) {
	var b booking.Booking
	err := d.pool.QueryRow(ctx,
		`UPDATE bookings SET status = $2
		 WHERE id = $1
		 RETURNING id, slot_id, user_id, status, conference_link, created_at`,
		id, status,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return booking.Booking{}, booking.ErrNotFound
	}
	if err != nil {
		return booking.Booking{}, err
	}
	return b, nil
}

func (d *DataManager) ListAll(ctx context.Context, offset, limit int) ([]booking.Booking, int, error) {
	var total int
	if err := d.pool.QueryRow(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := d.pool.Query(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings
		 ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []booking.Booking
	for rows.Next() {
		var b booking.Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		bookings = append(bookings, b)
	}
	if bookings == nil {
		bookings = []booking.Booking{}
	}
	return bookings, total, rows.Err()
}

func (d *DataManager) ListByUser(ctx context.Context, userID uuid.UUID) ([]booking.Booking, error) {
	rows, err := d.pool.Query(ctx,
		`SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		 FROM bookings b
		 JOIN slots s ON s.id = b.slot_id
		 WHERE b.user_id = $1
		   AND s.start_time >= NOW()
		 ORDER BY s.start_time`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []booking.Booking
	for rows.Next() {
		var b booking.Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	if bookings == nil {
		bookings = []booking.Booking{}
	}
	return bookings, rows.Err()
}

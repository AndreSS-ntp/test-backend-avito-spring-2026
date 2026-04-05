package roomrepo

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/room"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DataManager struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *DataManager {
	return &DataManager{pool: pool}
}

func (d *DataManager) Create(ctx context.Context, r room.Room) (room.Room, error) {
	var out room.Room
	err := d.pool.QueryRow(ctx,
		`INSERT INTO rooms (id, name, description, capacity)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, name, description, capacity, created_at`,
		r.ID, r.Name, r.Description, r.Capacity,
	).Scan(&out.ID, &out.Name, &out.Description, &out.Capacity, &out.CreatedAt)
	if err != nil {
		return room.Room{}, err
	}
	return out, nil
}

func (d *DataManager) List(ctx context.Context) ([]room.Room, error) {
	rows, err := d.pool.Query(ctx,
		`SELECT id, name, description, capacity, created_at FROM rooms ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []room.Room
	for rows.Next() {
		var r room.Room
		if err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.Capacity, &r.CreatedAt); err != nil {
			return nil, err
		}
		rooms = append(rooms, r)
	}
	if rooms == nil {
		rooms = []room.Room{}
	}
	return rooms, rows.Err()
}

func (d *DataManager) GetByID(ctx context.Context, id uuid.UUID) (room.Room, error) {
	var r room.Room
	err := d.pool.QueryRow(ctx,
		`SELECT id, name, description, capacity, created_at FROM rooms WHERE id = $1`,
		id,
	).Scan(&r.ID, &r.Name, &r.Description, &r.Capacity, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return room.Room{}, room.ErrNotFound
	}
	if err != nil {
		return room.Room{}, err
	}
	return r, nil
}

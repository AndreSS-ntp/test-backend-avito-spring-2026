package schedulerepo

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/schedule"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DataManager struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *DataManager {
	return &DataManager{pool: pool}
}

func (d *DataManager) Create(ctx context.Context, s schedule.Schedule) (schedule.Schedule, error) {
	var out schedule.Schedule
	var days []int32
	err := d.pool.QueryRow(ctx,
		`INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, room_id, days_of_week, start_time, end_time`,
		s.ID, s.RoomID, toInt32Slice(s.DaysOfWeek), s.StartTime, s.EndTime,
	).Scan(&out.ID, &out.RoomID, &days, &out.StartTime, &out.EndTime)
	if err != nil {
		if isUniqueViolation(err) {
			return schedule.Schedule{}, schedule.ErrAlreadyExists
		}
		return schedule.Schedule{}, err
	}
	out.DaysOfWeek = toIntSlice(days)
	return out, nil
}

func (d *DataManager) GetByRoomID(ctx context.Context, roomID uuid.UUID) (schedule.Schedule, error) {
	var s schedule.Schedule
	var days []int32
	err := d.pool.QueryRow(ctx,
		`SELECT id, room_id, days_of_week, start_time, end_time FROM schedules WHERE room_id = $1`,
		roomID,
	).Scan(&s.ID, &s.RoomID, &days, &s.StartTime, &s.EndTime)
	if errors.Is(err, pgx.ErrNoRows) {
		return schedule.Schedule{}, schedule.ErrNotFound
	}
	if err != nil {
		return schedule.Schedule{}, err
	}
	s.DaysOfWeek = toIntSlice(days)
	return s, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func toInt32Slice(ints []int) []int32 {
	out := make([]int32, len(ints))
	for i, v := range ints {
		out[i] = int32(v)
	}
	return out
}

func toIntSlice(ints []int32) []int {
	out := make([]int, len(ints))
	for i, v := range ints {
		out[i] = int(v)
	}
	return out
}

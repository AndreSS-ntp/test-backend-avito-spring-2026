package slotservice

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/schedule"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/domain/slot"
)

var slotNS = uuid.MustParse("f47ac10b-58cc-4372-a567-0e02b2c3d479")

type Repository interface {
	UpsertMany(ctx context.Context, slots []slot.Slot) error
	ListAvailableByRoomAndDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slot.Slot, error)
	GetByID(ctx context.Context, id uuid.UUID) (slot.Slot, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) EnsureSlotsForDate(ctx context.Context, sch schedule.Schedule, date time.Time) error {
	slots := GenerateSlotsForDate(sch, date)
	if len(slots) == 0 {
		return nil
	}
	return s.repo.UpsertMany(ctx, slots)
}

func (s *Service) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slot.Slot, error) {
	return s.repo.ListAvailableByRoomAndDate(ctx, roomID, date)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (slot.Slot, error) {
	return s.repo.GetByID(ctx, id)
}

func GenerateSlotsForDate(sch schedule.Schedule, date time.Time) []slot.Slot {
	y, m, d := date.UTC().Date()

	wd := int(date.UTC().Weekday())
	if wd == 0 {
		wd = 7
	}

	inSchedule := false
	for _, dow := range sch.DaysOfWeek {
		if dow == wd {
			inSchedule = true
			break
		}
	}
	if !inSchedule {
		return nil
	}

	startH, startM := parseHHMM(sch.StartTime)
	endH, endM := parseHHMM(sch.EndTime)

	slotStart := time.Date(y, m, d, startH, startM, 0, 0, time.UTC)
	dayEnd := time.Date(y, m, d, endH, endM, 0, 0, time.UTC)

	const dur = 30 * time.Minute
	var slots []slot.Slot
	for cur := slotStart; !cur.Add(dur).After(dayEnd); cur = cur.Add(dur) {
		end := cur.Add(dur)
		slots = append(slots, slot.Slot{
			ID:     deterministicUUID(sch.RoomID, cur),
			RoomID: sch.RoomID,
			Start:  cur,
			End:    end,
		})
	}
	return slots
}

func parseHHMM(s string) (hour, min int) {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return 0, 0
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	return h, m
}

func deterministicUUID(roomID uuid.UUID, start time.Time) uuid.UUID {
	data := roomID.String() + "|" + start.UTC().Format(time.RFC3339)
	return uuid.NewSHA1(slotNS, []byte(data))
}

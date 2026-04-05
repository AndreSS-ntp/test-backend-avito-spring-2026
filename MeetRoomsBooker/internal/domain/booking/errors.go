package booking

import "errors"

var (
	ErrNotFound      = errors.New("booking: not found")
	ErrAlreadyBooked = errors.New("booking: slot is already booked")
	ErrForbidden     = errors.New("booking: forbidden")
	ErrSlotInPast    = errors.New("booking: slot is in the past")
)

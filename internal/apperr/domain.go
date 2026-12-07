package apperr

import "errors"

var (
	ErrInvalidAvailableSeats = errors.New("available seats must be >= 1")
	ErrInvalidDepartureTime  = errors.New("departure time must be in the future")
	ErrInvalidPoints         = errors.New("from and to points must be different")
	ErrInvalidClientID       = errors.New("invalid client ID")

	ErrForbiddenClientId = errors.New("client is not owner this record")
	ErrTransitionStatus  = errors.New("сan not change status")
	ErrDuplicateAction   = errors.New("action already taken")
)

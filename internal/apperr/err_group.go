package apperr

import (
	"errors"
)

func GetErrGroup(err error) string {
	errorType := "internal_error"

	switch {
	case errors.Is(err, ErrInvalidAvailableSeats),
		errors.Is(err, ErrInvalidDepartureTime),
		errors.Is(err, ErrInvalidPoints),
		errors.Is(err, ErrInvalidClientID):
		errorType = "validation_error"

	case errors.Is(err, ErrForbiddenClientId):
		errorType = "forbidden"

	case errors.Is(err, ErrTransitionStatus),
		errors.Is(err, ErrDuplicateAction):
		errorType = "state_transition_error"

	case errors.Is(err, ErrNotFound):
		errorType = "not_found"

	case errors.Is(err, ErrCreateFailed),
		errors.Is(err, ErrUpdateFailed),
		errors.Is(err, ErrDatabase):
		errorType = "database_error"
	}

	return errorType
}

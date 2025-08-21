package errdefs

import "errors"

var (
	ErrOrderNotFound      = errors.New("ORDER_NOT_FOUND")
	ErrOrderAlreadyExists = errors.New("ORDER_ALREADY_EXISTS")
	ErrStorageExpired     = errors.New("STORAGE_EXPIRED")
	ErrValidationFailed   = errors.New("VALIDATION_FAILED")
	ErrDifferentUsers     = errors.New("DIFFERENT_USERS")
	ErrOrderIssued        = errors.New("ORDER_ALREADY_ISSUED")
	ErrLateReturn         = errors.New("LATE_RETURN")
	ErrWeightTooHeavy     = errors.New("WEIGHT_TOO_HEAVY")
	ErrInvalidPackage     = errors.New("INVALID_PACKAGE")
)

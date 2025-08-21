package commands

import (
	"errors"
	"fmt"
	"log"

	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
)

// PrintErr - выводит информацию об ошибке в соответствии с контрактом.
func PrintErr(err error) {
	var code string
	switch {
	case errors.Is(err, errdefs.ErrValidationFailed):
		code = "VALIDATION_FAILED"
	case errors.Is(err, errdefs.ErrOrderAlreadyExists):
		code = "ORDER_ALREADY_EXISTS"
	case errors.Is(err, errdefs.ErrOrderNotFound):
		code = "ORDER_NOT_FOUND"
	case errors.Is(err, errdefs.ErrStorageExpired):
		code = "STORAGE_EXPIRED"
	case errors.Is(err, errdefs.ErrOrderIssued):
		code = "ORDER_ALREADY_ISSUED"
	case errors.Is(err, errdefs.ErrDifferentUsers):
		code = "DIFFERENT_USERS"
	case errors.Is(err, errdefs.ErrLateReturn):
		code = "VALIDATION_FAILED"
	case errors.Is(err, errdefs.ErrWeightTooHeavy):
		code = "WEIGHT_TOO_HEAVY"
	case errors.Is(err, errdefs.ErrInvalidPackage):
		code = "INVALID_PACKAGE"
	default:
		code = "UNKNOWN_ERROR"
	}

	fmt.Printf("ERROR: %s: %v\n", code, err)
	if !errors.Is(err, errdefs.ErrValidationFailed) {
		log.Println(err)
	}
}

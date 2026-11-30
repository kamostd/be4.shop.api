package helpers

import (
	"fmt"

	"grpc_auth/internal/core/apperrors"
)

func ValidateString(field, value string, min, max int) error {
	l := len(value)
	switch {
	case l == 0:
		return fmt.Errorf("auth: %s: %w", field, apperrors.ErrEmpty)
	case l < min:
		return fmt.Errorf("auth: %s: min %d bytes, got %d: %w", field, min, l, apperrors.ErrInvalid)
	case l > max:
		return fmt.Errorf("auth: %s: max %d bytes, got %d: %w", field, max, l, apperrors.ErrTooLong)
	}
	return nil
}

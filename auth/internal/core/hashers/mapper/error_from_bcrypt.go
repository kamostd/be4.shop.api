package mapper

import (
	"errors"
	"fmt"
	"grpc_auth/internal/core/apperrors"

	"golang.org/x/crypto/bcrypt"
)

func FromBcryptCompare(err error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword),
		errors.Is(err, bcrypt.ErrPasswordTooLong):

		return apperrors.ErrInvalid

	default:
		return fmt.Errorf("%w: compare password: %w", apperrors.ErrInternal, err)
	}
}

func FromBcryptHash(err error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, bcrypt.ErrPasswordTooLong):
		return fmt.Errorf("password %w", apperrors.ErrTooLong)

	default:
		return fmt.Errorf("%w: hash password: %w", apperrors.ErrInternal, err)
	}
}

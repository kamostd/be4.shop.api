package types

import (
	"fmt"
	"net/mail"

	"grpc_auth/internal/core/apperrors"
)

const emailMaxBytes = 255

type Email string

func NewEmail(v string) (Email, error) {
	if len(v) == 0 {
		return "", fmt.Errorf("auth: email: %w", apperrors.ErrEmpty)
	}

	if len(v) > emailMaxBytes {
		return "", fmt.Errorf("auth: email: max %d bytes, got %d: %w", emailMaxBytes, len(v), apperrors.ErrTooLong)
	}

	addr, err := mail.ParseAddress(v)
	if err != nil || addr.Address != v {
		return "", fmt.Errorf("auth: email: %w", apperrors.ErrSyntax)
	}

	return Email(v), nil
}

func (e Email) String() string { return string(e) }

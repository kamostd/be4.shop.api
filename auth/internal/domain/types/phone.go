package types

import (
	"fmt"
	"regexp"

	"grpc_auth/internal/core/apperrors"
)

var phoneRegexp = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)

type Phone string

func NewPhone(v string) (Phone, error) {
	if v == "" {
		return "", fmt.Errorf("auth: phone: %w", apperrors.ErrEmpty)
	}

	if !phoneRegexp.MatchString(v) {
		return "", fmt.Errorf("auth: phone: expected E.164 format: %w", apperrors.ErrSyntax)
	}

	return Phone(v), nil
}

func (p Phone) String() string { return string(p) }

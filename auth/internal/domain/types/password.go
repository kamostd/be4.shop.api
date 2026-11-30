package types

import (
	"fmt"

	"grpc_auth/internal/core/apperrors"
	"grpc_auth/internal/domain/helpers"
)

const (
	passwordMinBytes = 5
	passwordMaxBytes = 21
)

const (
	passwordLen = 16

	lowers  = "abcdefghijkmnopqrstuvwxyz"
	uppers  = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	digits  = "23456789"
	symbols = "!@#$%^&*-_=+"

	allChars = lowers + uppers + digits + symbols
)

type Password string

func NewPassword(v string) (Password, error) {
	if v == "" {
		return "", fmt.Errorf("types: password: %w", apperrors.ErrEmpty)
	}

	if err := helpers.ValidateString("name", v, passwordMinBytes, passwordMaxBytes); err != nil {
		return "", err
	}

	return Password(v), nil
}

func GeneratePassword() (Password, error) {
	groups := []string{lowers, uppers, digits, symbols}

	buf := make([]byte, 0, passwordLen)

	for _, g := range groups {
		c, err := helpers.RandChar(g)
		if err != nil {
			return "", err
		}
		buf = append(buf, c)
	}

	for len(buf) < passwordLen {
		c, err := helpers.RandChar(allChars)
		if err != nil {
			return "", err
		}
		buf = append(buf, c)
	}

	for i := len(buf) - 1; i > 0; i-- {
		j, err := helpers.RandInt(i + 1)
		if err != nil {
			return "", err
		}
		buf[i], buf[j] = buf[j], buf[i]
	}

	return NewPassword(string(buf))
}

func (h Password) String() string { return string(h) }

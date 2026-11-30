package types

import "grpc_auth/internal/domain/helpers"

const (
	surnameMinBytes = 5
	surnameMaxBytes = 21
)

type Surname string

func NewSurname(v string) (Surname, error) {
	if err := helpers.ValidateString("surname", v, surnameMinBytes, surnameMaxBytes); err != nil {
		return "", err
	}

	return Surname(v), nil
}

func (s Surname) String() string { return string(s) }

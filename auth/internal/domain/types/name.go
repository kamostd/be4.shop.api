package types

import "grpc_auth/internal/domain/helpers"

const (
	nameMinBytes = 5
	nameMaxBytes = 21
)

type Name string

func NewName(v string) (Name, error) {
	if err := helpers.ValidateString("name", v, nameMinBytes, nameMaxBytes); err != nil {
		return "", err
	}

	return Name(v), nil
}

func (n Name) String() string { return string(n) }

// internal/domain/auth_credentials.go
package domain

import (
	"grpc_auth/internal/domain/types"

	"github.com/google/uuid"
)

type Credentials struct {
	Login    types.Login
	Password types.Password
}

func NewCredentials(login, password string) (Credentials, error) {
	l, err := types.NewLogin(login)
	if err != nil {
		return Credentials{}, err
	}
	p, err := types.NewPassword(password)
	if err != nil {
		return Credentials{}, err
	}

	return Credentials{
		Login:    l,
		Password: p,
	}, nil
}

func RestoreCredentials(login, password string) Credentials {
	return Credentials{
		Login:    types.Login(login),
		Password: types.Password(password),
	}
}

type Auth struct {
	Id   uuid.UUID
	Role types.Role

	Cred Credentials
}

func RestoreAuth(id uuid.UUID, role string, auth Credentials) Auth {
	return Auth{
		Id:   id,
		Cred: auth,
		Role: types.Role(role),
	}
}

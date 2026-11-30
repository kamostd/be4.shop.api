// auth/login.go
package types

import "grpc_auth/internal/domain/helpers"

const (
	loginMinBytes = 5
	loginMaxBytes = 21
)

type Login string

func NewLogin(v string) (Login, error) {
	if err := helpers.ValidateString("login", v, loginMinBytes, loginMaxBytes); err != nil {
		return "", err
	}
	return Login(v), nil
}

func (l Login) String() string { return string(l) }

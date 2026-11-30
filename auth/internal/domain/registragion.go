// internal/domain/auth.go
package domain

import (
	"fmt"

	"github.com/google/uuid"

	"grpc_auth/internal/core/apperrors"
	"grpc_auth/internal/domain/types"
)

type Registration struct {
	Id uuid.UUID

	Login    types.Login
	Name     types.Name
	Role     types.Role
	Surname  types.Surname
	Email    types.Email
	Password types.Password
	Phone    types.Phone
}

func NewRegistration(
	login, name, surname, email, hash, phone, role string,
) (Registration, error) {
	l, err := types.NewLogin(login)
	if err != nil {
		return Registration{}, err
	}
	n, err := types.NewName(name)
	if err != nil {
		return Registration{}, err
	}
	s, err := types.NewSurname(surname)
	if err != nil {
		return Registration{}, err
	}
	e, err := types.NewEmail(email)
	if err != nil {
		return Registration{}, err
	}
	h, err := types.NewPassword(hash)
	if err != nil {
		return Registration{}, err
	}
	p, err := types.NewPhone(phone)
	if err != nil {
		return Registration{}, err
	}

	r, err := types.NewRole(role)
	if err != nil {
		return Registration{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Registration{}, fmt.Errorf("auth: generate uuid: %w", apperrors.ErrInternal)
	}

	return Registration{
		Id:       id,
		Login:    l,
		Name:     n,
		Surname:  s,
		Email:    e,
		Password: h,
		Phone:    p,
		Role:     r,
	}, nil
}

func RestoreRegistration(
	id uuid.UUID,
	login, name, surname, email, hash, phone, role string,
) Registration {
	return Registration{
		Id:       id,
		Login:    types.Login(login),
		Name:     types.Name(name),
		Surname:  types.Surname(surname),
		Email:    types.Email(email),
		Password: types.Password(hash),
		Phone:    types.Phone(phone),
		Role:     types.Role(role),
	}
}

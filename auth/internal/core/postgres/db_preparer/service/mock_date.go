package service

import (
	"fmt"
	"grpc_auth/internal/domain"
)

const defaultPassword = "ChangeMe123aboba"

type userSeed struct {
	login, name, surname, email, phone, role string
}

var userSeeds = []userSeed{
	{"admin", "Admin", "Adminov", "admin@shop.local", "+37120000001", "admin"},
	{"manager", "Manager", "Managerov", "manager@shop.local", "+37120000002", "manager"},
	{"seller", "Seller", "Sellerov", "seller@shop.local", "+37120000003", "seller"},
	{"consult", "Consultant", "Consultov", "consultant@shop.local", "+37120000004", "consultant"},
	{"customer", "Customer", "Customerov", "customer@shop.local", "+37120000005", "customer"},
}

func DefaultUsers() ([]domain.Registration, error) {
	users := make([]domain.Registration, 0, len(userSeeds))

	for _, s := range userSeeds {
		u, err := domain.NewRegistration(
			s.login, s.name, s.surname, s.email,
			defaultPassword, s.phone, s.role,
		)
		if err != nil {
			return nil, fmt.Errorf("seed user %q: %w", s.login, err)
		}

		users = append(users, u)
	}

	return users, nil
}

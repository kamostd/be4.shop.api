// internal/domain/types/role.go
package types

import (
	"fmt"

	"grpc_auth/internal/core/apperrors"
)

type Role string

const (
	RoleCustomer   Role = "customer"
	RoleConsultant Role = "consultant"
	RoleSeller     Role = "seller"
	RoleManager    Role = "manager"
	RoleAdmin      Role = "admin"
)

func NewRole(v string) (Role, error) {
	if v == "" {
		return RoleCustomer, nil
	}

	switch r := Role(v); r {
	case RoleCustomer, RoleConsultant, RoleSeller, RoleManager, RoleAdmin:
		return r, nil
	}
	return "", fmt.Errorf("types: role %q: %w", v, apperrors.ErrInvalid)
}

func (r Role) String() string { return string(r) }

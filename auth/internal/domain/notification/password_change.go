package notification

import "grpc_auth/internal/domain/types"

type PasswordChange struct {
	Name     types.Name
	Surname  types.Surname
	Email    types.Email
	Login    types.Login
	Password types.Password
}

func RestorePasswordChange(name, surname, email, login, password string) PasswordChange {
	return PasswordChange{
		Name:     types.Name(name),
		Surname:  types.Surname(surname),
		Email:    types.Email(email),
		Login:    types.Login(login),
		Password: types.Password(password),
	}
}

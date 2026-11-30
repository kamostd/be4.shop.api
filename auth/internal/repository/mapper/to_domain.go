package mapper

import (
	"grpc_auth/internal/domain"
	"grpc_auth/internal/domain/notification"
	"grpc_auth/internal/repository/querys"
)

func AuthToDomain(model querys.Auth) domain.Auth {
	return domain.RestoreAuth(
		model.Id,
		model.Role,
		domain.RestoreCredentials(
			model.Login,
			model.Password,
		),
	)
}

func PasswordChangeToDomain(model querys.PasswordChange) notification.PasswordChange {
	return notification.RestorePasswordChange(
		model.Name,
		model.Surname,
		model.Email,
		model.Login,
		model.Password,
	)
}

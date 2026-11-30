package mapper

import (
	"grpc_auth/internal/domain"
	"grpc_auth/internal/repository/model"
	"time"
)

func RegistrationToModel(reg domain.Registration) model.UserRow {
	now := time.Now()

	return model.NewUserRow(
		reg.Id,
		reg.Login.String(),
		reg.Name.String(),
		reg.Surname.String(),
		reg.Email.String(),
		reg.Phone.String(),
		reg.Password.String(),
		reg.Role.String(),
		now,
		now,
	)
}

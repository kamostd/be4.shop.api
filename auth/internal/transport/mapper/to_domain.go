package mapper

import (
	apiv1 "contracts_proto/go"

	"grpc_auth/internal/domain"
	"grpc_auth/internal/domain/types"
)

func RegisterRequestToDomin(regReq *apiv1.RegisterRequest) (domain.Registration, error) {
	role, err := types.NewRole(types.RoleCustomer.String())
	if err != nil {
		return domain.Registration{}, err
	}

	return domain.NewRegistration(
		regReq.GetLogin(),
		regReq.GetName(),
		regReq.GetSurname(),
		regReq.GetEmail(),
		regReq.GetPassword(),
		regReq.GetPhone().GetE164Number(),
		role.String(),
	)
}

func AuthRequestToDomain(authReq *apiv1.AuthRequest) (domain.Credentials, error) {
	return domain.NewCredentials(
		authReq.GetLogin(),
		authReq.GetPassword(),
	)
}

func ResetRequest(email *apiv1.ResetRequest) (types.Email, error) {
	return types.NewEmail(email.GetEmail())
}

package mapper

import (
	apiv1 "contracts_proto/go"
	"shop_api/internal/domain"

	"google.golang.org/genproto/googleapis/type/phone_number"
)

func ToRegistration(data domain.RegistrationUser) *apiv1.RegisterRequest {
	return &apiv1.RegisterRequest{
		Name:     data.Name(),
		Surname:  data.Surname(),
		Email:    data.Email(),
		Password: data.Password(),
		Login:    data.Login(),
		Phone: &phone_number.PhoneNumber{
			Kind: &phone_number.PhoneNumber_E164Number{
				E164Number: data.Phone(),
			},
		},
	}
}

func ToAuthentication(data domain.AuthenticationUser) *apiv1.AuthRequest {
	return &apiv1.AuthRequest{
		Login:    data.Login(),
		Password: data.Password(),
	}
}

func ToResetPasswrod(email string) *apiv1.ResetRequest {
	return &apiv1.ResetRequest{
		Email: email,
	}
}

func ToValidateToken(token string) *apiv1.TokenRequest {
	return &apiv1.TokenRequest{
		Token: token,
	}
}

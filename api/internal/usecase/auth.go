package usecase

import (
	"context"
	apiv1 "contracts_proto/go"
	"shop_api/internal/domain"
	"shop_api/internal/usecase/mapper"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Client interface {
	Authentication(ctx context.Context, in *apiv1.AuthRequest, opts ...grpc.CallOption) (*apiv1.TokenResponse, error)
	Register(ctx context.Context, in *apiv1.RegisterRequest, opts ...grpc.CallOption) (*apiv1.TokenResponse, error)
	ResetPassword(ctx context.Context, in *apiv1.ResetRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	ValidateToken(ctx context.Context, in *apiv1.TokenRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
}

type AuthUsecase struct {
	client Client
}

func NewAuthUsecase(client Client) *AuthUsecase {
	return &AuthUsecase{
		client: client,
	}
}

func (a AuthUsecase) Registration(ctx context.Context, user domain.RegistrationUser) (string, error) {
	token, err := a.client.Register(ctx, mapper.ToRegistration(user))
	if err != nil {
		return "", mapper.ClientError(err)
	}

	return token.GetToken(), nil
}

func (a AuthUsecase) Authentication(ctx context.Context, user domain.AuthenticationUser) (string, error) {
	token, err := a.client.Authentication(ctx, mapper.ToAuthentication(user))
	if err != nil {
		return "", mapper.ClientError(err)
	}

	return token.GetToken(), nil
}

func (a AuthUsecase) ResetPassword(ctx context.Context, email string) error {
	if _, err := a.client.ResetPassword(ctx, mapper.ToResetPasswrod(email)); err != nil {
		return mapper.ClientError(err)
	}

	return nil
}

func (a AuthUsecase) ValidateToken(ctx context.Context, token string) error {
	if _, err := a.client.ValidateToken(ctx, mapper.ToValidateToken(token)); err != nil {
		return mapper.ClientError(err)
	}

	return nil
}

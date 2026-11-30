package transport

import (
	"context"
	apiv1 "contracts_proto/go"

	"grpc_auth/internal/domain"
	"grpc_auth/internal/domain/types"
	"grpc_auth/internal/transport/mapper"

	"buf.build/go/protovalidate"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type UserService interface {
	Authentication(ctx context.Context, authFromUser domain.Credentials) (string, error)
	Registration(ctx context.Context, reg domain.Registration) (string, error)
	RestorePasswrod(ctx context.Context, email types.Email) error
	ValidateToken(token string) error
}

type UserTransport struct {
	service UserService
	apiv1.UnimplementedAuthAPIServer
}

func NewUserTransport(service UserService) *UserTransport {
	return &UserTransport{
		service: service,
	}
}

func (u UserTransport) Register(ctx context.Context, req *apiv1.RegisterRequest) (*apiv1.TokenResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, mapper.AuthToGrpc(mapper.FromProtovalidate(err))
	}

	reg, err := mapper.RegisterRequestToDomin(req)
	if err != nil {
		return nil, mapper.AuthToGrpc(err)
	}

	token, err := u.service.Registration(ctx, reg)
	if err != nil {
		return nil, mapper.AuthToGrpc(err)

	}

	return &apiv1.TokenResponse{
		Token: token,
	}, nil
}

func (u UserTransport) Authentication(ctx context.Context, req *apiv1.AuthRequest) (*apiv1.TokenResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, mapper.AuthToGrpc(mapper.FromProtovalidate(err))
	}

	auth, err := mapper.AuthRequestToDomain(req)
	if err != nil {
		return nil, mapper.AuthToGrpc(err)

	}

	token, err := u.service.Authentication(ctx, auth)
	if err != nil {
		return nil, mapper.AuthToGrpc(err)

	}

	return &apiv1.TokenResponse{
		Token: token,
	}, nil
}

func (u UserTransport) ResetPassword(ctx context.Context, req *apiv1.ResetRequest) (*emptypb.Empty, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, mapper.ResetToGrpc(mapper.FromProtovalidate(err))
	}

	email, err := mapper.ResetRequest(req)
	if err != nil {
		return nil, mapper.ResetToGrpc(err)

	}

	if err := u.service.RestorePasswrod(ctx, email); err != nil {
		return nil, mapper.ResetToGrpc(err)

	}

	return &emptypb.Empty{}, nil
}

func (u UserTransport) ValidateToken(ctx context.Context, req *apiv1.TokenRequest) (*emptypb.Empty, error) {
	if err := u.service.ValidateToken(req.Token); err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return &emptypb.Empty{}, nil
}

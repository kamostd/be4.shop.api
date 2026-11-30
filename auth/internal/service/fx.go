package service

import (
	"grpc_auth/internal/transport"

	"go.uber.org/fx"
)

const moduleName = "service"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,
		fx.Provide(
			fx.Annotate(
				NewUserService,
				fx.As(new(transport.UserService)),
			),
		),
	)
}

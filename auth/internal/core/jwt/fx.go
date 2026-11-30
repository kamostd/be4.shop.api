package jwt

import (
	"grpc_auth/internal/service"

	"go.uber.org/fx"
)

const (
	moduleName = "jwt"
)

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewJwtProvider,
				fx.As(new(service.TokenProvider)),
			),
		),
	)
}

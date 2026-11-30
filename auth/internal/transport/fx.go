package transport

import (
	apiv1 "contracts_proto/go"

	"go.uber.org/fx"
)

const moduleName = "transport"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewUserTransport,
				fx.As(new(apiv1.AuthAPIServer)),
			),
		),
	)
}

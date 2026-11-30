package adapter

import (
	"grpc_auth/internal/notification"

	"go.uber.org/fx"
)

const moduleName = "adapter"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewCLI,
				fx.As(new(notification.Adapter)),
			),
		),
	)
}

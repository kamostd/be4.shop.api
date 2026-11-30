package notification

import (
	"grpc_auth/internal/service"

	"go.uber.org/fx"
)

const moduleName = "notification dispatcher"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewNotificationCLIDispatcher,
				fx.As(new(service.NotificationDispatcher)),
			),
		),
	)
}

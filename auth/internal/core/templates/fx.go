package templates

import (
	"grpc_auth/internal/notification"

	"go.uber.org/fx"
)

const moduleName = "template"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewTemplateRenderer,
				fx.As(new(notification.TemplateRenderer)),
			),
		),
	)
}

package validate

import (
	"shop_api/internal/transport"

	"go.uber.org/fx"
)

const moduleName = "validate"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,
		fx.Provide(
			fx.Annotate(
				NewValidate,
				fx.As(new(transport.Validator)),
			),
		),
	)
}

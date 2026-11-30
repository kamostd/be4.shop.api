package jwt

import (
	"shop_api/internal/transport"

	"go.uber.org/fx"
)

const moduleName = "token"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				func() *JwtExtractor {
					return &JwtExtractor{}
				},
				fx.As(new(transport.JwtExtractor)),
			),
		),
	)
}

package client

import (
	"shop_api/internal/usecase"

	"go.uber.org/fx"
)

const moduleName = "grpc client"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewClient,
				fx.As(new(usecase.Client)),
			),
		),
	)
}

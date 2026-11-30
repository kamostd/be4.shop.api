package client

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

const pgModuleName = "pg clinet"

func NewModule() fx.Option {
	return fx.Module(
		pgModuleName,

		fx.Provide(
			context.Background,

			fx.Annotate(
				NewClient,
				fx.As(new(DBTX)),
				fx.As(fx.Self()),
			),
		),

		fx.Invoke(func(
			lc fx.Lifecycle,
			pg *Client,
		) {
			lc.Append(
				fx.Hook{
					OnStop: func(ctx context.Context) error {
						pg.CloseClient()

						return nil
					},
				},
			)
		}),

		fx.Decorate(func(logger *zap.Logger) *zap.Logger {
			return logger.With(zap.String("module", pgModuleName))
		},
		),
	)
}

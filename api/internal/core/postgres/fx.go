package postgres

import (
	"context"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

const pgModuleName = "postgresql"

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

			provideTxManager,
		),

		fx.Supply(
			fx.Annotate(
				trmpgx.DefaultCtxGetter,
				fx.As(new(CtxGetter)),
			),
		),

		fx.Invoke(func(
			lc fx.Lifecycle,
			cfg Config,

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

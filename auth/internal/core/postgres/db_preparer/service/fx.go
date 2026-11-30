package service

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

const moduleName = "dbpreparer service"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			NewPreparer,
		),

		fx.Invoke(func(
			lc fx.Lifecycle,
			preparer *Preparer,
			cfg Config,
		) {
			lc.Append(
				fx.Hook{
					OnStart: func(ctx context.Context) error {
						if err := preparer.Prepare(ctx, cfg); err != nil {
							return err
						}

						return nil
					},
				},
			)
		}),

		fx.Decorate(func(logger *zap.Logger) *zap.Logger {
			return logger.With(zap.String("module", moduleName))
		},
		),
	)
}

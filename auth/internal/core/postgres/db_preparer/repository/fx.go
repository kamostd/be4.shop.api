package repository

import (
	"grpc_auth/internal/core/postgres/db_preparer/service"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

const moduleName = "dbpreparer reposioty"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewMigratorRepository,
				fx.As(new(service.MigratorRepository)),
			),

			fx.Annotate(
				NewSeederRepository,
				fx.As(new(service.SeederRepository)),
			),
		),

		fx.Decorate(func(logger *zap.Logger) *zap.Logger {
			return logger.With(zap.String("module", moduleName))
		},
		),
	)
}

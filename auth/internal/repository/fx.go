package repository

import (
	"grpc_auth/internal/service"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

const moduleName = "repository"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewUserRepository,
				fx.As(new(service.UserRepository)),
			),
		),

		fx.Decorate(func(logger *zap.Logger) *zap.Logger {
			return logger.With(zap.String("module name", moduleName))
		}),
	)
}

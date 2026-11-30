package server

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

const moduleName = "server"

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			NewGrpcServer,
		),

		fx.Invoke(func(ls fx.Lifecycle, server *GrpcServer) {
			ls.Append(
				fx.Hook{
					OnStart: func(context.Context) error {
						go server.Serve()

						return nil
					},
				},
			)
		}),

		fx.Decorate(func(logger *zap.Logger) *zap.Logger {
			return logger.With(zap.String("module", moduleName))
		}),
	)
}

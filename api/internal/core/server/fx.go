package server

import (
	"context"

	"github.com/gorilla/mux"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

const serverModuleName = "HTTP server"

func NewModule() fx.Option {
	return fx.Module(
		serverModuleName,

		fx.Provide(
			NewHTTPServer,

			fx.Annotate(
				func(server *HTTPServer) *mux.Router {
					return server.Router()
				},

				fx.ResultTags(`name:"main_router"`),
			),
		),
		fx.Decorate(
			func(logger *zap.Logger) *zap.Logger {
				return logger.With(zap.String("module", serverModuleName))
			},
		),

		fx.Invoke(func(lc fx.Lifecycle, server *HTTPServer) {
			lc.Append(
				fx.Hook{
					OnStart: func(ctx context.Context) error {
						server.ListenAndServe()

						return nil

					}, OnStop: func(ctx context.Context) error {
						return server.Server().Close()
					}},
			)
		}),
	)
}

package app

import (
	"grpc_auth/internal/core/adapter"
	"grpc_auth/internal/core/config"
	"grpc_auth/internal/core/hashers"
	"grpc_auth/internal/core/jwt"
	fx_logger "grpc_auth/internal/core/logger/fx"
	"grpc_auth/internal/core/postgres/client"
	preparer_reposioty "grpc_auth/internal/core/postgres/db_preparer/repository"
	preparer_service "grpc_auth/internal/core/postgres/db_preparer/service"
	"grpc_auth/internal/core/server"
	"grpc_auth/internal/core/templates"
	"grpc_auth/internal/notification"
	"grpc_auth/internal/repository"
	"grpc_auth/internal/service"
	"grpc_auth/internal/transport"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func New() *fx.App {
	return fx.New(
		config.NewModule(),
		fx_logger.NewModule(),
		client.NewModule(),
		repository.NewModule(),

		hashers.NewModule(),
		adapter.NewModule(),
		templates.NewModule(),
		notification.NewModule(),

		preparer_service.NewModule(),
		preparer_reposioty.NewModule(),

		jwt.NewModule(),

		service.NewModule(),
		transport.NewModule(),

		server.NewModule(),

		fx.WithLogger(func(logger *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: logger}
		}),
	)
}

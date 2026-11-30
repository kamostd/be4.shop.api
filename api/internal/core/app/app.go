package app

import (
	"shop_api/internal/core/client"
	"shop_api/internal/core/config"
	"shop_api/internal/core/jwt"
	"shop_api/internal/core/postgres"
	"shop_api/internal/core/server"
	"shop_api/internal/core/swagger"
	"shop_api/internal/core/validate"
	"shop_api/internal/repository"
	"shop_api/internal/transport"
	"shop_api/internal/usecase"

	fx_logger "shop_api/internal/core/logger/fx"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func New() *fx.App {
	return fx.New(
		fx_logger.NewModule(),
		config.NewModule(),
		postgres.NewModule(),
		server.NewModule(),
		swagger.NewModule(),
		client.NewModule(),
		jwt.NewModule(),
		validate.NewModule(),

		repository.NewModule(),
		usecase.NewModule(),
		transport.NewModule(),

		fx.WithLogger(func(logger *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: logger}
		}),
	)
}

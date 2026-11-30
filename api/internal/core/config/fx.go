package config

import (
	"shop_api/internal/core/client"
	"shop_api/internal/core/logger"
	"shop_api/internal/core/postgres"
	"shop_api/internal/core/server"

	"go.uber.org/fx"
)

const configModuleName = "config"

func NewModule() fx.Option {
	return fx.Module(
		configModuleName,

		fx.Provide(
			New,

			func(c *Config) postgres.Config { return c.Pg },
			func(c *Config) logger.Config { return c.Logger },
			func(c *Config) server.Config { return c.HTTPServer },
			func(c *Config) client.Config { return c.GRPCClient },
		),
	)
}

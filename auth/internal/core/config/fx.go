package config

import (
	"grpc_auth/internal/core/hashers"
	"grpc_auth/internal/core/jwt"
	"grpc_auth/internal/core/logger"
	"grpc_auth/internal/core/postgres/client"
	"grpc_auth/internal/core/postgres/db_preparer/service"
	"grpc_auth/internal/core/server"

	"go.uber.org/fx"
)

const configModuleName = "config"

func NewModule() fx.Option {
	return fx.Module(
		configModuleName,

		fx.Provide(
			New,

			func(c *Config) client.Config { return c.Pg },
			func(c *Config) logger.Config { return c.Logger },
			func(c *Config) server.Config { return c.GRPCServer },
			func(c *Config) hashers.Config { return c.Hasher },
			func(c *Config) jwt.Config { return c.Jwt },
			func(c *Config) service.Config { return c.DBPreparer },
		),
	)
}

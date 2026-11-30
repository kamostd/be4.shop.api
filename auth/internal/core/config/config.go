package config

import (
	"errors"
	"grpc_auth/internal/core/hashers"
	"grpc_auth/internal/core/jwt"
	"grpc_auth/internal/core/logger"
	"grpc_auth/internal/core/postgres/client"
	"grpc_auth/internal/core/postgres/db_preparer/service"
	"grpc_auth/internal/core/server"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

var (
	envFileName    = ".env.auth"
	configFileName = "config.auth.yaml"
)

type Config struct {
	AppName string `yaml:"app_name"`

	Pg         client.Config  `yaml:"postgres"`
	Logger     logger.Config  `yaml:"logger"`
	GRPCServer server.Config  `yaml:"grpc_server"`
	Hasher     hashers.Config `yaml:"hasher"`
	Jwt        jwt.Config     `yaml:"token"`

	DBPreparer service.Config `yaml:"db_preparer"`
}

func New() *Config {
	cfg := &Config{}

	if err := cleanenv.ReadConfig(configFileName, cfg); err != nil {
		panic(err)
	}

	if file, err := os.Open(envFileName); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			panic(err)
		}

		if err := cleanenv.ReadEnv(cfg); err != nil {
			panic(err)
		}
	} else {
		file.Close()

		if err := cleanenv.ReadConfig(envFileName, cfg); err != nil {
			panic(err)
		}
	}

	return cfg
}

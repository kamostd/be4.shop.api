package config

import (
	"errors"
	"os"
	"shop_api/internal/core/client"
	"shop_api/internal/core/logger"
	"shop_api/internal/core/postgres"
	"shop_api/internal/core/server"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	configName = "config.api.yaml"
	envName    = ".env.api"
)

type Config struct {
	AppName string `yaml:"app_name"`

	Pg         postgres.Config `yaml:"postgres"`
	Logger     logger.Config   `yaml:"logger"`
	HTTPServer server.Config   `yaml:"http_server"`
	GRPCClient client.Config   `yaml:"grpc_client"`
}

func New() *Config {
	cfg := &Config{}

	if err := cleanenv.ReadConfig(configName, cfg); err != nil {
		panic(err)
	}

	if file, err := os.Open(envName); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			panic(err)
		}

		if err := cleanenv.ReadEnv(cfg); err != nil {
			panic(err)
		}
	} else {
		file.Close()

		if err := cleanenv.ReadConfig(envName, cfg); err != nil {
			panic(err)
		}
	}

	return cfg
}

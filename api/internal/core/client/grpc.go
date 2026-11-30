package client

import (
	apiv1 "contracts_proto/go"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Config struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

func (c Config) addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

type GrpcClient struct {
	apiv1.AuthAPIClient
}

func NewClient(c Config) *GrpcClient {
	conn, err := grpc.NewClient(
		c.addr(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}

	return &GrpcClient{
		apiv1.NewAuthAPIClient(conn),
	}
}

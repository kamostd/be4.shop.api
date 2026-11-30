package server

import (
	"errors"
	"fmt"
	"net"

	apiv1 "contracts_proto/go"

	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type Config struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

func (c Config) addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

type GrpcServer struct {
	server *grpc.Server
	lis    net.Listener
	logger *zap.Logger
}

func NewGrpcServer(
	handlers apiv1.AuthAPIServer,
	logger *zap.Logger,
	config Config,
) (*GrpcServer, error) {
	lis, err := net.Listen("tcp", config.addr())
	if err != nil {
		return nil, err
	}

	server := grpc.NewServer()

	apiv1.RegisterAuthAPIServer(server, handlers)

	return &GrpcServer{
		logger: logger,
		server: server,
		lis:    lis,
	}, nil
}

func (g *GrpcServer) Serve() {
	g.logger.Info(
		"gRPC server listening",
		zap.String("addr", g.lis.Addr().String()),
	)

	if err := g.server.Serve(g.lis); err != nil &&
		!errors.Is(err, grpc.ErrServerStopped) {
		g.logger.Error(
			"gRPC server error",
			zap.String("addr", g.lis.Addr().String()),
			zap.Error(err),
		)
	}
}

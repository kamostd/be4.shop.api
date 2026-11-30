package fx

import (
	"context"
	"errors"
	"grpc_auth/internal/core/logger"
	"syscall"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

func ProvideLogger(lc fx.Lifecycle, cfg logger.Config) (*zap.Logger, error) {
	logger, _, err := logger.New(cfg)
	if err != nil {
		return nil, err
	}

	lc.Append(
		fx.Hook{
			OnStop: func(ctx context.Context) error {
				if err := logger.Sync(); err != nil {
					if !errors.Is(err, syscall.EINVAL) && !errors.Is(err, syscall.ENOTTY) {
						return err
					}
				}
				return nil
			},
		},
	)

	return logger, nil
}

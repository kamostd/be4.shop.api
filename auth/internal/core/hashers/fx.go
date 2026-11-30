package hashers

import (
	preparer_service "grpc_auth/internal/core/postgres/db_preparer/service"
	"grpc_auth/internal/service"

	"go.uber.org/fx"
)

const (
	moduleName = "hasher"
)

func NewModule() fx.Option {
	return fx.Module(
		moduleName,

		fx.Provide(
			fx.Annotate(
				NewHasher,
				fx.As(new(service.Hasher)),
			),

			fx.Annotate(
				NewHasher,
				fx.As(new(preparer_service.PwHasher)),
			),
		),
	)
}

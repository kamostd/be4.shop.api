package repository

import (
	"shop_api/internal/usecase"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

const repositoryModuleName = "repository module"

func NewModule() fx.Option {
	return fx.Module(
		repositoryModuleName,
		fx.Provide(
			fx.Annotate(
				NewClientRepository,
				fx.As(new(usecase.ClientRepository)),
			),

			fx.Annotate(
				NewAddressRepository,
				fx.As(new(usecase.AddressForCilentRepository)),
				fx.As(new(usecase.AddressForSupplierRepository)),
			),

			fx.Annotate(
				NewProductRepository,
				fx.As(new(usecase.ProductChangeImageRepository)),
				fx.As(new(usecase.ProductRepository)),
			),

			fx.Annotate(
				NewSupplierRepository,
				fx.As(new(usecase.SupplierRepository)),
			),

			fx.Annotate(
				NewImageRepository,
				fx.As(new(usecase.ImageRepository)),
			),
		),

		fx.Decorate(func(logger *zap.Logger) *zap.Logger {
			return logger.With(zap.String("module", repositoryModuleName))
		}),
	)
}

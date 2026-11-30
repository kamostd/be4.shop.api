package usecase

import (
	"shop_api/internal/transport"

	"go.uber.org/fx"
)

const usecaseModuleName = "usecase module"

func NewModule() fx.Option {
	return fx.Module(
		usecaseModuleName,
		fx.Provide(
			fx.Annotate(
				NewClientUsecase,
				fx.As(new(transport.ClientUsecase)),
			),

			fx.Annotate(
				NewImageUsecase,
				fx.As(new(transport.ImageUsecase)),
			),

			fx.Annotate(
				NewProductUsecase,
				fx.As(new(transport.ProductUsecase)),
			),

			fx.Annotate(
				NewSupplierUsecase,
				fx.As(new(transport.SupplierUsecase)),
			),

			fx.Annotate(
				NewAuthUsecase,
				fx.As(new(transport.AuthService)),
			),

			fx.Annotate(
				NewAuthUsecase,
				fx.As(new(transport.AuthenticatorService)),
			),
		),
	)
}

package fx

import (
	"go.uber.org/fx"
)

const loggerModuleName = "logger"

func NewModule() fx.Option {
	return fx.Module(
		loggerModuleName,

		fx.Provide(
			ProvideLogger,
		),
	)
}

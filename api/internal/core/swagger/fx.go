package swagger

import (
	"github.com/gorilla/mux"
	"go.uber.org/fx"
)

const swaggerModuleName = "swagger"

func NewModule() fx.Option {
	return fx.Module(
		swaggerModuleName,

		fx.Invoke(
			fx.Annotate(
				func(router *mux.Router) {
					Routing(router)
				},

				fx.ParamTags(`name:"main_router"`),
			),
		),
	)
}

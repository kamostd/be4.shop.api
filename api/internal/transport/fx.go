package transport

import (
	"fmt"

	"github.com/gorilla/mux"
	"go.uber.org/fx"
)

const transportModuleName = "transport module"

type Protected interface {
	Routing(router *mux.Router, guards Guards)
}

func NewModule() fx.Option {
	return fx.Module(
		transportModuleName,

		fx.Provide(
			fx.Annotate(
				NewSupplierTransport,
				fx.As(new(Protected)),
				fx.ResultTags(`group:"protected"`),
			),

			fx.Annotate(
				NewProductTransport,
				fx.As(new(Protected)),
				fx.ResultTags(`group:"protected"`),
			),

			fx.Annotate(
				NewImageTransport,
				fx.As(new(Protected)),
				fx.ResultTags(`group:"protected"`),
			),

			fx.Annotate(
				NewClientTransport,
				fx.As(new(Protected)),
				fx.ResultTags(`group:"protected"`),
			),

			fx.Annotate(
				func(router *mux.Router) *mux.Router {
					return router.PathPrefix(fmt.Sprintf("%s%s", apiPath, v1Path)).Subrouter()
				},

				fx.ParamTags(`name:"main_router"`),
				fx.ResultTags(`name:"api_router"`),
			),

			NewAuthTransport,

			NewGuards,
			NewAuthenticator,
		),

		fx.Invoke(
			fx.Annotate(
				func(
					routs []Protected,
					router *mux.Router,
					authenticator *Authenticator,
					guards Guards,
				) {
					for _, r := range routs {
						sub := router.NewRoute().Subrouter()

						sub.Use(authenticator.Middleware)
						r.Routing(sub, guards)
					}
				},

				fx.ParamTags(
					`group:"protected"`,
					`name:"api_router"`,
					``,
					``,
				),
			),
		),

		fx.Invoke(
			fx.Annotate(
				func(router *mux.Router, handlers *AuthTransport) {
					handlers.Routing(router)
				},
				fx.ParamTags(
					`name:"api_router"`,
					``,
				),
			),
		),
	)
}

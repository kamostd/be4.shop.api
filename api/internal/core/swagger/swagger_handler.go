package swagger

import (
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "shop_api/docs"
)

func Routing(router *mux.Router) {
	router.PathPrefix("/swagger/").Handler(
		httpSwagger.Handler(),
	).Methods(http.MethodGet)
}

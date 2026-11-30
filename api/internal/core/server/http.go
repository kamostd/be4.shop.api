package server

import (
	"errors"
	"net/http"
	"sync/atomic"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type HTTPServer struct {
	addr       string
	mainRouter *mux.Router
	logger     *zap.Logger
	server     *http.Server

	IsServerOn atomic.Bool
}

func NewHTTPServer(c Config, logger *zap.Logger) *HTTPServer {
	return &HTTPServer{
		addr:       c.Addr(),
		mainRouter: mux.NewRouter(),
		logger:     logger,
		server:     nil,
		IsServerOn: atomic.Bool{},
	}
}

func (h *HTTPServer) Router() *mux.Router {
	if h.mainRouter == nil {
		h.mainRouter = mux.NewRouter()
	}

	return h.mainRouter
}

func (h *HTTPServer) Server() *http.Server {
	if h.server == nil {
		h.server = &http.Server{
			Addr:    h.addr,
			Handler: h.mainRouter,
		}
	}

	return h.server
}

func (h *HTTPServer) ListenAndServe() {
	if err := h.Router().Walk(func(
		route *mux.Route,
		router *mux.Router,
		ancestors []*mux.Route,
	) error {
		path, err := route.GetPathTemplate()
		if err != nil {
			path = "<no path>"
			h.logger.Debug("failed to get route path template", zap.Error(err))
		}

		methods, err := route.GetMethods()
		if err != nil {
			return nil
		}

		h.logger.Info(
			"route registered",
			zap.Strings("methods", methods),
			zap.String("path", path),
		)

		return nil
	}); err != nil {
		h.logger.Error(
			"failed walt to routs",
			zap.Error(err),
		)
	}

	go func() {
		if h.IsServerOn.Load() == true {
			return
		}
		h.IsServerOn.Store(true)
		defer h.IsServerOn.Store(false)

		if err := h.Server().ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				panic(err)
			}
		}
	}()

	h.logger.Info(
		"http server starting...",
	)

}

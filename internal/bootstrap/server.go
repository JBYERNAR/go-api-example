package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

type HTTPServer struct {
	server *http.Server
	logger logger.Logger
}

func NewHTTPServer(address string, handler http.Handler, log logger.Logger) *HTTPServer {
	if log == nil {
		log = logger.Nop{}
	}

	return &HTTPServer{
		server: &http.Server{
			Addr:              address,
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
		},
		logger: log,
	}
}

func (s *HTTPServer) Start() error {
	s.logger.Info("starting http server", "address", s.server.Addr)

	err := s.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	s.logger.Info("stopping http server")
	return s.server.Shutdown(ctx)
}

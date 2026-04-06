package bootstrap

import (
	"context"
	"net/http"

	"github.com/JBYERNAR/go-clean-architecture-example/internal/transport/rest/httputil"
	orderhttp "github.com/JBYERNAR/go-clean-architecture-example/internal/transport/rest/order"
	userhttp "github.com/JBYERNAR/go-clean-architecture-example/internal/transport/rest/user"
)

type App struct {
	server *HTTPServer
	deps   *Dependencies
	cancel context.CancelFunc
}

func NewApp(cfg Config) (*App, error) {
	deps, err := NewDependencies(cfg)
	if err != nil {
		return nil, err
	}

	busCtx, busCancel := context.WithCancel(context.Background())
	deps.Start(busCtx)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httputil.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	orderHandler := orderhttp.NewHandler(deps.OrderUseCase)
	orderHandler.Register(mux)
	userHandler := userhttp.NewHandler(deps.UserUseCase)
	userHandler.Register(mux)

	return &App{
		server: NewHTTPServer(cfg.HTTP.Address, mux, deps.Logger),
		deps:   deps,
		cancel: busCancel,
	}, nil
}

func (a *App) Run() error {
	return a.server.Start()
}

func (a *App) Stop(ctx context.Context) error {
	var err error
	if a.server != nil {
		err = a.server.Shutdown(ctx)
	}
	if a.cancel != nil {
		a.cancel()
	}
	if a.deps != nil {
		if shutdownErr := a.deps.Shutdown(ctx); err == nil {
			err = shutdownErr
		}
	}
	return err
}

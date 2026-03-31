package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	stdlog "github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/logger/stdlog"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/notification/lognotifier"
	postgresorder "github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/postgres/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/transport/rest/httputil"
	orderhttp "github.com/JBYERNAR/go-clean-architecture-example/internal/transport/rest/order"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
	_ "github.com/lib/pq"
)

type App struct {
	server *HTTPServer
	db     *sql.DB
}

func NewApp(cfg Config) (*App, error) {
	log := stdlog.New()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := sql.Open("postgres", cfg.Postgres.DSN)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	repo := postgresorder.New(db)
	notifier := lognotifier.New(log)
	orderUseCase := orderuc.New(repo, notifier, log)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httputil.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	orderHandler := orderhttp.NewHandler(orderUseCase)
	orderHandler.Register(mux)

	return &App{
		server: NewHTTPServer(cfg.HTTP.Address, mux, log),
		db:     db,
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
	if a.db != nil {
		a.db.Close()
	}
	return err
}

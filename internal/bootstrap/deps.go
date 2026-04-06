package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	domainstorage "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/storage"
	inmemoryevent "github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/event/inmemory"
	stdlog "github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/logger/stdlog"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/notification/lognotifier"
	postgresorder "github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/postgres/order"
	postgresuser "github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/postgres/user"
	localstorage "github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/storage/local"
	s3storage "github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/storage/s3"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
	useruc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/user"
	_ "github.com/lib/pq"
)

type Dependencies struct {
	Logger       logger.Logger
	OrderUseCase orderuc.UseCase
	UserUseCase  useruc.UseCase
	Bus          *inmemoryevent.Bus
	db           *sql.DB
}

func NewDependencies(cfg Config) (*Dependencies, error) {
	log := stdlog.New()
	db, err := openPostgres(cfg.Postgres)
	if err != nil {
		return nil, err
	}

	storage, err := newObjectStorage(cfg.Storage)
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	bus := inmemoryevent.New(cfg.Worker.EventBuffer, log)
	listener := lognotifier.New(log)
	bus.Subscribe(domainorder.EventNameOrderCreated, listener)
	bus.Subscribe(domainorder.EventNameOrderStatusUpdated, listener)

	return &Dependencies{
		Logger:       log,
		OrderUseCase: orderuc.New(postgresorder.New(db), bus, log),
		UserUseCase:  useruc.New(postgresuser.New(db), storage, log),
		Bus:          bus,
		db:           db,
	}, nil
}

func (d *Dependencies) Start(ctx context.Context) {
	d.Bus.Start(ctx)
}

func (d *Dependencies) Shutdown(ctx context.Context) error {
	var err error
	if d.Bus != nil {
		err = d.Bus.Shutdown(ctx)
	}
	if d.db != nil {
		if closeErr := d.db.Close(); err == nil {
			err = closeErr
		}
	}
	return err
}

func newObjectStorage(cfg StorageConfig) (domainstorage.ObjectStorage, error) {
	switch strings.ToLower(cfg.Driver) {
	case "", "local":
		return localstorage.New(cfg.Local.RootDir)
	case "s3":
		return s3storage.New(s3storage.Config{
			Bucket:       cfg.S3.Bucket,
			Region:       cfg.S3.Region,
			Endpoint:     cfg.S3.Endpoint,
			AccessKey:    cfg.S3.AccessKey,
			SecretKey:    cfg.S3.SecretKey,
			BaseURL:      cfg.S3.BaseURL,
			UsePathStyle: cfg.S3.UsePathStyle,
		})
	default:
		return nil, fmt.Errorf("unsupported storage driver %q", cfg.Driver)
	}
}

func openPostgres(cfg PostgresConfig) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	if err := db.PingContext(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}

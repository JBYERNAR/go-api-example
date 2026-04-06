package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JBYERNAR/go-clean-architecture-example/internal/bootstrap"
	ordercli "github.com/JBYERNAR/go-clean-architecture-example/internal/transport/cli/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/worker"
)

func main() {
	cfg, err := bootstrap.LoadConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	deps, err := bootstrap.NewDependencies(cfg)
	if err != nil {
		log.Fatalf("bootstrap dependencies: %v", err)
	}

	appCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	deps.Start(appCtx)

	args := os.Args[1:]
	if len(args) == 0 || args[0] == "run" {
		checker := worker.NewStuckOrdersChecker(deps.OrderUseCase, deps.Logger, cfg.Worker.StuckOrderAfter)
		checker.Start(appCtx, cfg.Worker.CronInterval)

		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
	} else {
		runner := ordercli.NewRunner(deps.OrderUseCase, os.Stdout)
		if err := runner.Run(appCtx, args); err != nil {
			log.Fatalf("run worker command: %v", err)
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	cancel()
	if err := deps.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown worker: %v", err)
	}
}

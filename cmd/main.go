package main

import (
	"context"
	"fmt"
	"go-layered-template/internal/bootstrap"
	"go-layered-template/internal/route"
	"go-layered-template/pkg/logger"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"time"

	"github.com/joho/godotenv"
)

const (
	httpServerMode = "http"
)

func main() {
	time.Local = time.UTC

	runtime.GOMAXPROCS(runtime.NumCPU())
	args := os.Args[1:]
	mode := httpServerMode
	if len(args) > 0 {
		mode = args[0]
	}

	envPaths := []string{
		"../../../.env", "../../.env", "../.env", ".env", "/app/.env",
	}

	var loadErr error
	for _, path := range envPaths {
		if loadErr = godotenv.Load(path); loadErr == nil {
			break
		}
	}

	if loadErr != nil {
		logger.Warn("Warning: .env file not found (this is OK in Docker, env vars will be used)")
	}

	appContainer, err := bootstrap.NewContainer()
	if err != nil {
		logger.Errorw("Failed to initialize application container: ", err)
		os.Exit(1)
	}
	defer appContainer.Close()

	switch mode {
	case httpServerMode:
		logger.Info("Starting API Server...")

		appRouter := route.ServeHTTP(appContainer)

		server := &http.Server{
			Addr:    fmt.Sprintf(":%d", appContainer.Config.ServerConfig.Port),
			Handler: appRouter,
		}

		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt)

		go func() {
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logger.Errorw("Failed to to start server. Error: ", err)
			}
		}()

		<-sigCh

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			logger.Errorw("Failed to shutdown server. Error: ", err)
		}

		logger.Info("Server Shutdown Gracefully...")
	}

}

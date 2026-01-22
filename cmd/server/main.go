package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"

	"github.com/example/gokit-microservice/internal/endpoint"
	"github.com/example/gokit-microservice/internal/service"
	"github.com/example/gokit-microservice/internal/transport"
)

func main() {
	// Initialize logger
	var logger log.Logger
	logger = log.NewLogfmtLogger(os.Stderr)
	logger = log.With(logger, "ts", log.DefaultTimestampUTC)
	logger = log.With(logger, "caller", log.DefaultCaller)

	// Get configuration from environment
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		level.Error(logger).Log("msg", "OPENAI_API_KEY environment variable is required")
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize service
	var svc service.Service
	svc = service.NewService(apiKey)
	svc = service.NewLoggingMiddleware(logger, svc)

	// Create endpoints
	endpoints := endpoint.MakeEndpoints(svc)

	// Create HTTP handler
	httpHandler := transport.NewHTTPHandler(endpoints, logger)

	// Start server
	errs := make(chan error)

	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errs <- fmt.Errorf("%s", <-c)
	}()

	go func() {
		level.Info(logger).Log("msg", "HTTP server starting", "port", port)
		errs <- http.ListenAndServe(":"+port, httpHandler)
	}()

	level.Error(logger).Log("exit", <-errs)
}

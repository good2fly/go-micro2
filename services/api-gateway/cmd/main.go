package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ride-sharing/services/api-gateway/internal/api"
	"ride-sharing/services/api-gateway/internal/grpc_conn"
	"ride-sharing/shared/env"
)

var (
	httpAddr = env.GetString("HTTP_ADDR", ":8081")
)

func main() {
	//	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	slog.Info("Starting API Gateway")

	grpcConn, err := grpc_conn.NewConnection()
	if err != nil {
		slog.Error("Unable to open gRPC connection", "error", err)
		return
	}
	defer grpcConn.Close()

	api := api.NewApiConfig(grpcConn)
	handler := api.Routes()
	server := &http.Server{
		Addr:    httpAddr,
		Handler: handler,
	}

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		slog.Error("Error starting the API Gateway server", "error", err)
	case s := <-signals:
		slog.Warn("Server shutdown", "signal", s)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			slog.Error("Server shutdown failed", "error", err)
			server.Close()
		}
		slog.Info("Server shutdown complete")
	}
}

package main

import (
	"api/internal/app"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
)

func main() {
	// caught go exception
	defer func() {
		if r := recover(); r != nil {
			slog.Error(
				"critical panic recovered in server",
				"panic", r,
				"stack", string(debug.Stack()),
			)
			os.Exit(1)
		}
	}()

	// SIGINT, SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.RunServer(ctx); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}

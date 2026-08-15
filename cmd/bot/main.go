package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"wiki-subscription/internal/bot"
	"wiki-subscription/internal/shared/logging"
)

func main() {
	_ = godotenv.Load(".env")
	if err := logging.Configure("group-subscription-bot"); err != nil {
		fmt.Fprintf(os.Stderr, "logging configuration failed: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			logging.LogPanic("bot_process", recovered)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	slog.Info("bot process starting", "event", "bot_process_starting", "component", "bot")
	go func() {
		<-ctx.Done()
		slog.Info("bot process shutdown requested", "event", "bot_process_shutdown_requested", "component", "bot", "reason", ctx.Err())
	}()

	app, err := bot.NewApp(ctx)
	if err != nil {
		slog.Error("bot initialization failed", "event", "bot_initialization_failed", "component", "bot", "error", err)
		os.Exit(1)
	}

	if err := app.Run(ctx); err != nil {
		slog.Error("bot process failed", "event", "bot_process_failed", "component", "bot", "error", err)
		os.Exit(1)
	}
	slog.Info("bot process stopped", "event", "bot_process_stopped", "component", "bot")
}

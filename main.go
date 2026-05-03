package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/handler"

	"github.com/hyduez/ec-characterizer/internal"
	"github.com/hyduez/ec-characterizer/internal/commands"
)

func main() {
	shouldSyncCommands := flag.Bool("sync-commands", false, "Whether to sync commands to discord")
	flag.Parse()

	slog.Info("Starting all modules (internal)")

	b := internal.New("unknown")

	h := handler.New()
	h.Command("/test", commands.TestHandler)

	if err := b.Initialize(h, bot.NewListenerFunc(b.OnReady)); err != nil {
		slog.Error("Something happened:", slog.Any("err", err))
		os.Exit(-1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := b.Client.OpenGateway(ctx); err != nil {
		slog.Error("Failed to open gateway", slog.Any("err", err))
		os.Exit(-1)
	}

	if *shouldSyncCommands {
		slog.Info("Syncing commands")
		if err := handler.SyncCommands(b.Client, commands.Commands, nil); err != nil {
			slog.Error("Failed to sync commands", slog.Any("err", err))
		}
	}

	slog.Info("Bot is running. Press CTRL-C to exit.")
	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM)
	<-s
	slog.Info("Shutting down bot...")
}

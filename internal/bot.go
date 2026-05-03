package internal

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
)

type Bot struct {
	Client *bot.Client
	Commit string
}

func New(commit string) *Bot {
	return &Bot{
		Commit: commit,
	}
}

func (b *Bot) Initialize(listeners ...bot.EventListener) error {
	allListeners := append([]bot.EventListener{}, listeners...)

	token := os.Getenv("disgo_token")
	if token == "" {
		return errors.New("disgo_token must be declared to run it")
	}

	client, err := disgo.New(token,
		bot.WithGatewayConfigOpts(gateway.WithBrowser("Discord iOS"), gateway.WithIntents(
			gateway.IntentGuilds,
			gateway.IntentGuildMessages,
			gateway.IntentMessageContent,
		)),
		bot.WithCacheConfigOpts(cache.WithCaches(cache.FlagGuilds)),
		bot.WithEventListeners(allListeners...),
	)

	if err != nil {
		return err
	}

	b.Client = client
	return nil
}

func (b *Bot) OnReady(_ *events.Ready) {
	slog.Info("bot-template ready")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := b.Client.SetPresence(ctx, gateway.WithPlayingActivity("Aqui con mi pana JavaScript Daniel"), gateway.WithOnlineStatus(discord.OnlineStatusOnline)); err != nil {
		slog.Error("Failed to set presence", slog.Any("err", err))
	}
}

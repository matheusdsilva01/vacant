package main

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"vacant/internal/adapters/config"
	"vacant/internal/adapters/discord"
	"vacant/internal/adapters/locale"
	"vacant/internal/adapters/logging"
	"vacant/internal/app"
)

type serveFunc func(
	ctx context.Context,
	cfg config.Config,
	messages app.Messages,
	emoji app.TagEmoji,
	log *slog.Logger,
	opts ...discord.BotOption,
) error

func main() {
	os.Exit(runWithSignals(os.Args[1:], os.LookupEnv, os.Stdout))
}

func runWithSignals(
	args []string,
	lookup func(string) (string, bool),
	stdout io.Writer,
) int {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx, args, lookup, stdout, discord.Serve)
}

func newLogger(w io.Writer, level slog.Leveler, cfg config.Config) *slog.Logger {
	return logging.New(w, level, cfg.DiscordToken.Reveal())
}

func run(
	ctx context.Context,
	_ []string,
	lookup func(string) (string, bool),
	stdout io.Writer,
	serve serveFunc,
) int {
	cfg, err := config.Load(lookup)
	if err != nil {
		logging.New(stdout, slog.LevelError).Error("invalid config", "error", err)
		return 1
	}

	log := newLogger(stdout, slog.LevelInfo, cfg)
	messages, emoji, err := locale.LoadTexts(cfg.MessageLocale)
	if err != nil {
		log.ErrorContext(ctx, "cannot load the message bundle and the tag emoji table", "error", err)
		return 1
	}

	log.InfoContext(ctx, "bot starting")
	if err := serve(ctx, cfg, messages, emoji, log); err != nil {
		log.ErrorContext(ctx, "bot failed", "error", err)
		return 1
	}
	log.Info("bot stopped")
	return 0
}

package main

import (
	"context"
	"os/signal"
	"syscall"
	"test-telegram-bot/internal/repo"
	"test-telegram-bot/internal/repo/postgres"
	"test-telegram-bot/internal/service"
	"test-telegram-bot/internal/transport/telegram"
	"test-telegram-bot/pkg/config"
	"test-telegram-bot/pkg/logger"
	"time"

	"gopkg.in/telebot.v3"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cfg := config.MustLoadConfig()

	appLogger := logger.NewLogger(*cfg)
	appLogger.InitLogger()

	appLogger.Info("initializing pool")
	pool, err := postgres.NewPostgres(ctx, 3, cfg, appLogger)
	if err != nil {
		appLogger.Fatal("Error initializing DB pool: %w", err)
	}
	defer pool.Close()

	appLogger.Info("initializing repository")
	repos := repo.NewRepo(appLogger, pool)

	appLogger.Info("initializing services")
	services := service.NewService(cfg, appLogger, service.Deps{
		TgUserRepo:         repos.TgUserRepo,
		RegisteredUserRepo: repos.RegisteredUserRepo,
		SessionStore:       repos.SessionStore,
	})

	appLogger.Info("creating telegram bot")
	tb, err := telebot.NewBot(telebot.Settings{
		Token:  cfg.Bot.Token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		panic(err)
	}

	appLogger.Info("handler registration")
	handler := telegram.NewHandler(tb, telegram.Deps{
		RegistrationService: services.RegistrationService,
	})
	handler.RegisterRoutes()

	appLogger.Info("starting telegram bot")
	go tb.Start()
	appLogger.Info("telegram bot started")
	<-ctx.Done()
	tb.Stop()
}

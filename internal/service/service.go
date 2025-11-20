package service

import (
	"test-telegram-bot/pkg/config"
	"test-telegram-bot/pkg/logger"
)

type Deps struct {
	TgUserRepo         TgUserRepo
	RegisteredUserRepo RegisteredUserRepo
	SessionStore       SessionStore
}

type Service struct {
	config              *config.Config
	RegistrationService RegistrationService
}

func NewService(config *config.Config, logger logger.Logger, deps Deps) *Service {
	return &Service{
		config:              config,
		RegistrationService: NewRegistrationService(logger, deps.TgUserRepo, deps.RegisteredUserRepo, deps.SessionStore),
	}
}

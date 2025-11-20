package repo

import (
	"test-telegram-bot/pkg/logger"

	"github.com/jackc/pgx/v4/pgxpool"
)

type Repo struct {
	logger             logger.Logger
	TgUserRepo         TgUserRepo
	RegisteredUserRepo RegisteredUserRepo
	SessionStore       SessionStore
}

func NewRepo(logger logger.Logger, pool *pgxpool.Pool) Repo {
	return Repo{
		logger:             logger,
		TgUserRepo:         NewTgUserRepo(pool),
		RegisteredUserRepo: NewRegisteredUser(pool),
		SessionStore:       NewSessionStore(),
	}
}

package postgres

import (
	"context"
	"fmt"
	"test-telegram-bot/pkg/config"
	"test-telegram-bot/pkg/logger"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

func NewPostgres(ctx context.Context, maxAttempts int, cfg *config.Config, logger logger.Logger) (*pgxpool.Pool, error) {
	var err error
	var pool *pgxpool.Pool

	dsn := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DB.User,
		cfg.DB.Password,
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Name,
	)

	parsedConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	parsedConfig.MaxConns = int32(cfg.DB.MaxOpenConns)
	parsedConfig.MaxConnLifetime = cfg.DB.ConnMaxLifetime
	parsedConfig.MaxConnIdleTime = cfg.DB.ConnMaxIdleTime

	err = DoWithTries(func() error {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()

		pool, err = pgxpool.ConnectConfig(ctx, parsedConfig)
		if err != nil {
			logger.Errorf("DB connection error. %v", err)
			return err
		}

		if err := pool.Ping(ctx); err != nil {
			logger.Errorf("DB ping error. %v\n", err)
			return err
		}

		return nil
	}, maxAttempts, 5*time.Second)

	return pool, err
}

package repo

import (
	"context"
	"errors"
	"test-telegram-bot/internal/apperrors"
	"test-telegram-bot/internal/domain"
	"test-telegram-bot/internal/repo/postgres"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type TgUserRepo struct {
	pool *pgxpool.Pool
}

type RegisteredUserRepo struct {
	pool *pgxpool.Pool
}

func NewTgUserRepo(pool *pgxpool.Pool) TgUserRepo {
	return TgUserRepo{pool: pool}
}

func NewRegisteredUser(pool *pgxpool.Pool) RegisteredUserRepo {
	return RegisteredUserRepo{pool: pool}
}

func (r TgUserRepo) Create(ctx context.Context, userModel domain.TgUserModel) error {
	const op = "repo.TgUserRepo.Create"
	q := `INSERT INTO tg_users (id, is_registered) VALUES ($1, $2)`

	if _, err := r.pool.Exec(
		ctx,
		q,
		userModel.ID,
		userModel.IsRegistered,
	); err != nil {
		if postgres.IsUniqueViolation(err) {
			return apperrors.Wrap(op, apperrors.ErrUserAlreadyExists)
		}
		err = postgres.ParsePgError(err)

		return apperrors.Wrap(op, err)
	}

	return nil
}

func (r TgUserRepo) ByID(ctx context.Context, userID int64) (domain.TgUserModel, error) {
	const op = "repo.TgUserRepo.ByID"
	q := `SELECT id, is_registered FROM tg_users WHERE id = $1`

	var tgUserModel domain.TgUserModel
	if err := r.pool.QueryRow(
		ctx,
		q,
		userID,
	).Scan(
		&tgUserModel.ID,
		&tgUserModel.IsRegistered,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.TgUserModel{}, apperrors.Wrap(op, apperrors.ErrUserNotFound)
		}
		err = postgres.ParsePgError(err)

		return domain.TgUserModel{}, apperrors.Wrap(op, err)
	}

	return tgUserModel, nil
}

func (r TgUserRepo) Update(ctx context.Context, tgUserModel domain.TgUserModel) error {
	const op = "repo.TgUserRepo.Update"
	q := `
	UPDATE tg_users
	SET is_registered = $1
	WHERE id = $2
	`

	if _, err := r.pool.Exec(
		ctx,
		q,
		tgUserModel.IsRegistered,
		tgUserModel.ID,
	); err != nil {
		err = postgres.ParsePgError(err)

		return apperrors.Wrap(op, err)
	}

	return nil
}

func (r RegisteredUserRepo) Create(ctx context.Context, regUserModel domain.RegisteredUserModel) error {
	const op = "repo.RegisteredUserRepo.Create"
	q := `INSERT INTO registered_users (id, username, full_name, phone, email) VALUES ($1, $2, $3, $4, $5)`

	if _, err := r.pool.Exec(
		ctx,
		q,
		regUserModel.ID,
		regUserModel.Username,
		regUserModel.FullName,
		regUserModel.Phone,
		regUserModel.Email,
	); err != nil {
		if postgres.IsUniqueViolation(err) {
			return apperrors.Wrap(op, apperrors.ErrUserAlreadyExists)
		}
		err = postgres.ParsePgError(err)

		return apperrors.Wrap(op, err)
	}

	return nil
}

func (r RegisteredUserRepo) ByID(ctx context.Context, userID int64) (domain.RegisteredUserModel, error) {
	const op = "repo.RegisteredUserRepo.ByID"
	q := `SELECT id, username, full_name, phone, email FROM registered_users WHERE id = $1`

	var regUserModel domain.RegisteredUserModel
	if err := r.pool.QueryRow(
		ctx,
		q,
		userID,
	).Scan(
		&regUserModel.ID,
		&regUserModel.Username,
		&regUserModel.FullName,
		&regUserModel.Phone,
		&regUserModel.Email,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.RegisteredUserModel{}, apperrors.Wrap(op, apperrors.ErrUserNotFound)
		}
		err = postgres.ParsePgError(err)

		return domain.RegisteredUserModel{}, apperrors.Wrap(op, err)
	}

	return regUserModel, nil
}

func (r RegisteredUserRepo) Update(ctx context.Context, regUserModel domain.RegisteredUserModel) error {
	const op = "repo.RegisteredUserRepo.Update"
	q := `
UPDATE registered_users
SET 
    username = $1,
    full_name = $2,
    phone = $3,
    email = $4
WHERE id = $5
`
	if _, err := r.pool.Exec(
		ctx,
		q,
		regUserModel.Username,
		regUserModel.FullName,
		regUserModel.Phone,
		regUserModel.Email,
	); err != nil {
		err = postgres.ParsePgError(err)

		return apperrors.Wrap(op, err)
	}

	return nil
}

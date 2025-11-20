package service

import (
	"context"
	"errors"
	"regexp"
	"test-telegram-bot/internal/apperrors"
	"test-telegram-bot/internal/domain"
	"test-telegram-bot/pkg/logger"
	"unicode/utf8"
)

type SessionStore interface {
	Get(ctx context.Context, userID int64) (domain.RegSessionModel, error)
	Create(ctx context.Context, userID int64, session domain.RegSessionModel) error
	Update(ctx context.Context, userID int64, session domain.RegSessionModel) error
	Delete(ctx context.Context, userID int64) error
}

type TgUserRepo interface {
	Create(ctx context.Context, user domain.TgUserModel) error
	ByID(ctx context.Context, userID int64) (domain.TgUserModel, error)
	Update(ctx context.Context, user domain.TgUserModel) error
}

type RegisteredUserRepo interface {
	Create(ctx context.Context, userModel domain.RegisteredUserModel) error
	ByID(ctx context.Context, userID int64) (domain.RegisteredUserModel, error)
	Update(ctx context.Context, user domain.RegisteredUserModel) error
}

type RegistrationService struct {
	logger             logger.Logger
	sessionStore       SessionStore
	tgUserRepo         TgUserRepo
	registeredUserRepo RegisteredUserRepo
}

func NewRegistrationService(logger logger.Logger, tgUserRepo TgUserRepo, regUserRepo RegisteredUserRepo, sessionStore SessionStore) RegistrationService {
	return RegistrationService{
		logger:             logger,
		tgUserRepo:         tgUserRepo,
		registeredUserRepo: regUserRepo,
		sessionStore:       sessionStore,
	}
}

func (s RegistrationService) HandleCommandStart(ctx context.Context, username string, userID int64) (string, error) {
	const op = "RegistrationService.HandleCommandStart"
	greeting := "Привет, это бот для регистрации на платформе Testing\n"
	if username == "" {
		return greeting + "В вашем профиле отсутствует юзернейм." +
			" Для начала регистрации добавьте юзернейм и введите команду /start.", nil
	}

	tgUser, err := s.tgUserRepo.ByID(ctx, userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			if err := s.handleNewUser(ctx, username, userID); err != nil {
				return "", err
			}

			return greeting + "Введите ваш ФИО полностью", nil
		}

		s.logger.Errorf("failed to find user: %v", err)
		return "", apperrors.Wrap(op, err)
	}

	if !tgUser.IsRegistered {
		_, err := s.sessionStore.Get(ctx, userID)
		if err != nil {
			if errors.Is(err, apperrors.ErrSessionDoesNotExist) {
				if err := s.sessionStore.Create(ctx, userID, domain.RegSessionModel{
					State:    domain.StateRegFullName,
					Username: username,
				}); err != nil {
					s.logger.Errorf("failed to save session: %v", err)

					return "", apperrors.Wrap(op, err)
				}

				return greeting + "Введите ваш ФИО полностью", nil
			}
			s.logger.Errorf("failed to find session: %v", err)

			return "", apperrors.Wrap(op, err)
		}

		if err := s.sessionStore.Update(ctx, userID, domain.RegSessionModel{
			State:    domain.StateRegFullName,
			Username: username,
		}); err != nil {
			s.logger.Errorf("failed to update session: %v", err)

			return "", apperrors.Wrap(op, err)
		}

		return "Введенные данные удалены, повторная попытка регистрации:\nВведите ваш ФИО полностью", nil
	}

	registeredUser, err := s.registeredUserRepo.ByID(ctx, userID)
	if err != nil {
		s.logger.Errorf("failed to find user data: %v", err)

		return "", apperrors.Wrap(op, err)
	}

	reply := "Вы уже зарегистрированы, ваши данные:" +
		"\nЮзернейм Telegram: " + registeredUser.Username +
		"\nФИО: " + registeredUser.FullName +
		"\nНомер телефона: " + registeredUser.Phone +
		"\nemail: " + registeredUser.Email

	return reply, nil
}

func (s RegistrationService) handleNewUser(ctx context.Context, username string, userID int64) error {
	const op = "RegistrationService.handleNewUser"
	if err := s.tgUserRepo.Create(ctx, domain.TgUserModel{
		ID:           userID,
		IsRegistered: false,
	}); err != nil {
		s.logger.Errorf("failed to register user: %v", err)

		return apperrors.Wrap(op, err)
	}

	if err := s.sessionStore.Create(ctx, userID, domain.RegSessionModel{
		State:    domain.StateRegFullName,
		Username: username,
	}); err != nil {
		s.logger.Errorf("failed to save session: %v", err)

		return apperrors.Wrap(op, err)
	}

	return nil
}

func (s RegistrationService) HandleMessage(ctx context.Context, userID int64, message string) (string, error) {
	const op = "RegistrationService.HandleMessage"
	tgUser, err := s.tgUserRepo.ByID(ctx, userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			if err := s.tgUserRepo.Create(ctx, domain.TgUserModel{
				ID:           userID,
				IsRegistered: false,
			}); err != nil {
				s.logger.Errorf("failed to register user: %v", err)

				return "", apperrors.Wrap(op, err)
			}

			return "Привет, это бот для регистрации на платформе Testing\n" +
				"Для начала регистрации введите команду /start.", nil
		}
		s.logger.Errorf("failed to find user: %v", err)

		return "", apperrors.Wrap(op, err)
	}

	if tgUser.IsRegistered {
		return "Вы уже зарегистрированы", nil
	}

	session, err := s.sessionStore.Get(ctx, userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrSessionDoesNotExist) {
			return "Нераспознанная команда, введите /start для начала регистрации", nil
		}

		s.logger.Errorf("failed to find session: %v", err)
		return "", apperrors.Wrap(op, err)
	}

	switch session.State {
	case domain.StateRegFullName:
		return s.handleFullName(ctx, userID, session, message)
	case domain.StateRegPhone:
		return s.handlePhone(ctx, userID, session, message)
	case domain.StateRegEmail:
		return s.handleEmail(ctx, userID, session, message)
	}

	s.logger.Error("impossible point: %v", err)
	return "", apperrors.Wrap(op, errors.New("unhandled error"))
}

func (s RegistrationService) handleFullName(ctx context.Context, userID int64, sessionModel domain.RegSessionModel, message string) (string, error) {
	const op = "RegistrationService.handleFullName"

	sessionModel.State = domain.StateRegPhone
	sessionModel.FullName = message
	if err := s.sessionStore.Update(ctx, userID, sessionModel); err != nil {
		s.logger.Errorf("failed to save session: %v", err)

		return "", apperrors.Wrap(op, err)
	}

	return "Введите номер телефона", nil
}

func (s RegistrationService) handlePhone(ctx context.Context, userID int64, sessionModel domain.RegSessionModel, message string) (string, error) {
	const op = "RegistrationService.handlePhone"

	var e164Regexp = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
	if !e164Regexp.MatchString(message) {
		return "Неверный формат записи номера телефона, попробуйте еще раз", nil
	}

	sessionModel.State = domain.StateRegEmail
	sessionModel.Phone = message
	if err := s.sessionStore.Update(ctx, userID, sessionModel); err != nil {
		s.logger.Errorf("failed to save session: %v", err)

		return "", apperrors.Wrap(op, err)
	}

	return "Введите email", nil
}

func (s RegistrationService) handleEmail(ctx context.Context, userID int64, sessionModel domain.RegSessionModel, message string) (string, error) {
	const op = "RegistrationService.handleEmail"

	emailRegexp := regexp.MustCompile("^[^\\s@]+@[^\\s@]+\\.[^\\s@]+$")
	if !emailRegexp.MatchString(message) || utf8.RuneCountInString(message) > 255 {
		return "Неверный формат записи email, попробуйте ещё раз", nil
	}

	sessionModel.Email = message
	registeredUserModel := domain.RegisteredUserModel{
		ID:       userID,
		Username: sessionModel.Username,
		FullName: sessionModel.FullName,
		Phone:    sessionModel.Phone,
		Email:    sessionModel.Email,
	}

	if err := s.registeredUserRepo.Create(ctx, registeredUserModel); err != nil {
		s.logger.Errorf("failed to save user: %v", err)

		return "", apperrors.Wrap(op, err)
	}

	if err := s.tgUserRepo.Update(ctx, domain.TgUserModel{
		ID:           userID,
		IsRegistered: true,
	}); err != nil {
		s.logger.Errorf("failed to update user: %v", err)

		return "", apperrors.Wrap(op, err)
	}

	if err := s.sessionStore.Delete(ctx, userID); err != nil {
		s.logger.Errorf("failed to delete session: %v", err)

		return "", apperrors.Wrap(op, err)
	}

	reply := "Регистрация успешна, ваши данные:" +
		"\nЮзернейм Telegram: " + registeredUserModel.Username +
		"\nФИО: " + registeredUserModel.FullName +
		"\nНомер телефона: " + registeredUserModel.Phone +
		"\nemail: " + registeredUserModel.Email

	return reply, nil
}

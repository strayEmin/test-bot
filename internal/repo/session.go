package repo

import (
	"context"
	"test-telegram-bot/internal/apperrors"
	"test-telegram-bot/internal/domain"
)

type SessionStore struct {
	m map[int64]*domain.RegSessionModel
}

func NewSessionStore() SessionStore {
	return SessionStore{m: make(map[int64]*domain.RegSessionModel)}
}

func (s SessionStore) Get(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
	session, ok := s.m[userID]
	if !ok {
		return domain.RegSessionModel{}, apperrors.ErrSessionDoesNotExist
	}

	return *session, nil
}

func (s SessionStore) Create(ctx context.Context, userID int64, session domain.RegSessionModel) error {
	if _, ok := s.m[userID]; ok {
		return apperrors.ErrSessionAlreadyExists
	}
	s.m[userID] = &session

	return nil
}

func (s SessionStore) Update(ctx context.Context, userID int64, session domain.RegSessionModel) error {
	if _, ok := s.m[userID]; !ok {
		return apperrors.ErrSessionDoesNotExist
	}
	s.m[userID] = &session

	return nil
}

func (s SessionStore) Delete(ctx context.Context, userID int64) error {
	if _, ok := s.m[userID]; !ok {
		return apperrors.ErrSessionDoesNotExist
	}

	delete(s.m, userID)
	return nil
}

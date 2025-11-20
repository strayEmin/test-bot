package apperrors

import (
	"errors"
	"fmt"
)

var (
	ErrUserNotFound         = errors.New("user not found")
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrSessionDoesNotExist  = errors.New("session does not exist")
	ErrInvalidPhoneNumber   = errors.New("invalid phone number")
	ErrSessionAlreadyExists = errors.New("session already exists")
)

func Wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}

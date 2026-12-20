package domain

import "errors"

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrPetNotFound     = errors.New("pet not found")
	ErrEmailExists     = errors.New("email already exists")
	ErrInvalidLogin    = errors.New("invalid email or password")
	ErrEncryptPassword = errors.New("failed to encrypt password")
)

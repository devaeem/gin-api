package domain

import "errors"

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrPetNotFound         = errors.New("pet not found")
	ErrPetCategoryNotFound = errors.New("pet category not found")
	ErrPetCategoryExists   = errors.New("pet category already exists")
	ErrPetCategoryInUse    = errors.New("pet category is in use")
	ErrEmailExists         = errors.New("email already exists")
	ErrInvalidLogin        = errors.New("invalid email or password")
	ErrEncryptPassword     = errors.New("failed to encrypt password")
)

package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/devaeem/api/internal/domain"
	"github.com/devaeem/api/internal/pkg/password"
	"github.com/devaeem/api/internal/pkg/token"
	"github.com/google/uuid"
)

type AuthUsecase struct {
	users     domain.UserRepository
	jwtSecret string
	jwtExpire time.Duration
}

func NewAuthUsecase(users domain.UserRepository, jwtSecret string, jwtExpire time.Duration) *AuthUsecase {
	return &AuthUsecase{users: users, jwtSecret: jwtSecret, jwtExpire: jwtExpire}
}

func (u *AuthUsecase) Login(ctx context.Context, email, plainPassword string) (string, error) {
	user, err := u.users.FindByEmail(ctx, strings.ToLower(email))
	if errors.Is(err, domain.ErrUserNotFound) {
		return "", domain.ErrInvalidLogin
	}
	if err != nil {
		return "", err
	}

	if !password.Verify(plainPassword, user.Password) {
		return "", domain.ErrInvalidLogin
	}

	return token.Create(user.ID, u.jwtSecret, u.jwtExpire)
}

func (u *AuthUsecase) Me(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	return u.users.FindByID(ctx, userID)
}

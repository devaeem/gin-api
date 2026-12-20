package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/devaeem/api/internal/domain"
	"github.com/devaeem/api/internal/pkg/password"
	"github.com/google/uuid"
)

type UserUsecase struct {
	users domain.UserRepository
}

func NewUserUsecase(users domain.UserRepository) *UserUsecase {
	return &UserUsecase{users: users}
}

func (u *UserUsecase) Create(ctx context.Context, user *domain.User) error {
	hash, err := password.Hash(user.Password)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrEncryptPassword, err)
	}

	user.Password = hash
	user.Email = strings.ToLower(user.Email)
	return u.users.Create(ctx, user)
}

func (u *UserUsecase) List(ctx context.Context, limit, offset int) ([]domain.User, int64, error) {
	return u.users.List(ctx, limit, offset)
}

func (u *UserUsecase) GetByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return u.users.FindByID(ctx, id)
}

func (u *UserUsecase) Update(ctx context.Context, id uuid.UUID, fullName, phone string) error {
	return u.users.Update(ctx, id, fullName, phone)
}

func (u *UserUsecase) Remove(ctx context.Context, id uuid.UUID) error {
	return u.users.Delete(ctx, id)
}

func (u *UserUsecase) Restore(ctx context.Context, id uuid.UUID) error {
	return u.users.Restore(ctx, id)
}

func (u *UserUsecase) ChangePassword(ctx context.Context, id uuid.UUID, newPassword string) error {
	hash, err := password.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrEncryptPassword, err)
	}
	return u.users.UpdatePassword(ctx, id, hash)
}

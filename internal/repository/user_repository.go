package repository

import (
	"context"
	"errors"

	"github.com/devaeem/api/internal/domain"
	"github.com/devaeem/api/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func toDomainUser(row model.User) domain.User {
	return domain.User{
		ID:        row.ID,
		Email:     row.Email,
		Password:  row.Password,
		FullName:  row.FullName,
		Role:      row.Role,
		Phone:     row.Phone,
		Provider:  row.Provider,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	row := model.User{
		Email:    user.Email,
		Password: user.Password,
		FullName: user.FullName,
		Role:     user.Role,
		Phone:    user.Phone,
		Provider: user.Provider,
	}
	err := r.db.WithContext(ctx).Create(&row).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.ErrEmailExists
	}
	if err != nil {
		return err
	}

	*user = toDomainUser(row)
	return nil
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]domain.User, int64, error) {
	var rows []model.User
	var total int64

	query := r.db.WithContext(ctx).Model(&model.User{}).Count(&total)
	err := query.Order("created_at DESC, id").Limit(limit).Offset(offset).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	var users []domain.User
	for _, row := range rows {
		users = append(users, toDomainUser(row))
	}
	return users, total, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var row model.User
	err := r.db.WithContext(ctx).First(&row, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, domain.ErrUserNotFound
	}
	return toDomainUser(row), err
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	var row model.User
	err := r.db.WithContext(ctx).First(&row, "email = ?", email).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, domain.ErrUserNotFound
	}
	return toDomainUser(row), err
}

func (r *UserRepository) Update(ctx context.Context, id uuid.UUID, fullName, phone string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Updates(&model.User{
		FullName: fullName,
		Phone:    phone,
	})
	return checkFound(result, domain.ErrUserNotFound)
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	result := r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("password", hash)
	return checkFound(result, domain.ErrUserNotFound)
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.User{}, "id = ?", id)
	return checkFound(result, domain.ErrUserNotFound)
}

func (r *UserRepository) Restore(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Unscoped().Model(&model.User{}).
		Where("id = ? AND deleted_at IS NOT NULL", id).
		Update("deleted_at", nil)
	return checkFound(result, domain.ErrUserNotFound)
}

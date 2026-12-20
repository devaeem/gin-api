package repository

import (
	"context"
	"errors"

	"github.com/devaeem/api/internal/domain"
	"github.com/devaeem/api/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PetCategoryRepository struct {
	db *gorm.DB
}

func NewPetCategoryRepository(db *gorm.DB) *PetCategoryRepository {
	return &PetCategoryRepository{db: db}
}

func toDomainPetCategory(row model.PetCategory) domain.PetCategory {
	return domain.PetCategory{ID: row.ID, Name: row.Name}
}

func (r *PetCategoryRepository) Create(ctx context.Context, name string) error {
	err := r.db.WithContext(ctx).Create(&model.PetCategory{Name: name}).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.ErrPetCategoryExists
	}
	return err
}

func (r *PetCategoryRepository) List(ctx context.Context) ([]domain.PetCategory, error) {
	var rows []model.PetCategory
	if err := r.db.WithContext(ctx).Order("name").Find(&rows).Error; err != nil {
		return nil, err
	}

	var categories []domain.PetCategory
	for _, row := range rows {
		categories = append(categories, toDomainPetCategory(row))
	}
	return categories, nil
}

func (r *PetCategoryRepository) FindByID(ctx context.Context, id uuid.UUID) (domain.PetCategory, error) {
	var row model.PetCategory
	err := r.db.WithContext(ctx).First(&row, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.PetCategory{}, domain.ErrPetCategoryNotFound
	}
	return toDomainPetCategory(row), err
}

func (r *PetCategoryRepository) Update(ctx context.Context, id uuid.UUID, name string) error {
	result := r.db.WithContext(ctx).Model(&model.PetCategory{}).Where("id = ?", id).Update("name", name)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return domain.ErrPetCategoryExists
	}
	return checkFound(result, domain.ErrPetCategoryNotFound)
}

func (r *PetCategoryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.PetCategory{}, "id = ?", id)
	if errors.Is(result.Error, gorm.ErrForeignKeyViolated) {
		return domain.ErrPetCategoryInUse
	}
	return checkFound(result, domain.ErrPetCategoryNotFound)
}

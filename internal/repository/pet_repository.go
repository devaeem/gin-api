package repository

import (
	"context"
	"errors"

	"github.com/devaeem/api/internal/domain"
	"github.com/devaeem/api/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PetRepository struct {
	db *gorm.DB
}

func NewPetRepository(db *gorm.DB) *PetRepository {
	return &PetRepository{db: db}
}

func toDomainPet(row model.Pet) domain.Pet {
	return domain.Pet{
		ID:        row.ID,
		Name:      row.Name,
		UserID:    row.UserID,
		User:      toDomainUser(row.User),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *PetRepository) Create(ctx context.Context, pet *domain.Pet) error {
	row := model.Pet{
		Name:   pet.Name,
		UserID: pet.UserID,
	}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return err
	}

	*pet = toDomainPet(row)
	return nil
}

func (r *PetRepository) List(ctx context.Context, limit, offset int) ([]domain.PetListItem, int64, error) {
	var pets []domain.PetListItem
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Pet{}).Count(&total)
	err := query.Select("pets.*, users.full_name AS user_name").
		Joins("JOIN users ON users.id = pets.user_id").
		Order("pets.created_at DESC, pets.id").
		Limit(limit).Offset(offset).
		Find(&pets).Error
	return pets, total, err
}

func (r *PetRepository) FindByID(ctx context.Context, id uuid.UUID) (domain.Pet, error) {
	var row model.Pet
	err := r.db.WithContext(ctx).Preload("User").First(&row, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Pet{}, domain.ErrPetNotFound
	}
	return toDomainPet(row), err
}

func (r *PetRepository) Update(ctx context.Context, id uuid.UUID, name string) error {
	result := r.db.WithContext(ctx).Model(&model.Pet{}).Where("id = ?", id).Update("name", name)
	return checkFound(result, domain.ErrPetNotFound)
}

func (r *PetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.Pet{}, "id = ?", id)
	return checkFound(result, domain.ErrPetNotFound)
}

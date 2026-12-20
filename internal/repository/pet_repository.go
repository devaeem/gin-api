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
	var category *domain.PetCategory
	if row.Category != nil {
		found := toDomainPetCategory(*row.Category)
		category = &found
	}

	var vaccines []domain.Vaccine
	for _, vaccine := range row.Vaccines {
		vaccines = append(vaccines, domain.Vaccine{
			ID:           vaccine.ID,
			PetID:        vaccine.PetID,
			Name:         vaccine.Name,
			VaccinatedAt: vaccine.VaccinatedAt,
		})
	}

	return domain.Pet{
		ID:             row.ID,
		Name:           row.Name,
		CategoryID:     row.CategoryID,
		Category:       category,
		Breed:          row.Breed,
		BirthDate:      row.BirthDate,
		ChronicDisease: row.ChronicDisease,
		Medication:     row.Medication,
		Description:    row.Description,
		WeightKg:       row.WeightKg,
		HeightCm:       row.HeightCm,
		ImageDoc:       row.ImageDoc,
		Vaccines:       vaccines,
		UserID:         row.UserID,
		User:           toDomainUser(row.User),
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
}

func (r *PetRepository) Create(ctx context.Context, pet *domain.Pet) error {
	row := model.Pet{
		Name:           pet.Name,
		CategoryID:     pet.CategoryID,
		Breed:          pet.Breed,
		BirthDate:      pet.BirthDate,
		ChronicDisease: pet.ChronicDisease,
		Medication:     pet.Medication,
		Description:    pet.Description,
		WeightKg:       pet.WeightKg,
		HeightCm:       pet.HeightCm,
		ImageDoc:       pet.ImageDoc,
		UserID:         pet.UserID,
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
	err := query.Select("pets.*, users.full_name AS user_name, pet_categories.name AS category_name").
		Joins("JOIN users ON users.id = pets.user_id").
		Joins("LEFT JOIN pet_categories ON pet_categories.id = pets.category_id").
		Order("pets.created_at DESC, pets.id").
		Limit(limit).Offset(offset).
		Find(&pets).Error
	return pets, total, err
}

func (r *PetRepository) FindByID(ctx context.Context, id uuid.UUID) (domain.Pet, error) {
	var row model.Pet
	err := r.db.WithContext(ctx).Preload("User").Preload("Category").Preload("Vaccines").First(&row, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Pet{}, domain.ErrPetNotFound
	}
	return toDomainPet(row), err
}

func (r *PetRepository) Update(ctx context.Context, id uuid.UUID, pet domain.Pet) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Updates(&model.Pet{
		Name:           pet.Name,
		CategoryID:     pet.CategoryID,
		Breed:          pet.Breed,
		BirthDate:      pet.BirthDate,
		ChronicDisease: pet.ChronicDisease,
		Medication:     pet.Medication,
		Description:    pet.Description,
		WeightKg:       pet.WeightKg,
		HeightCm:       pet.HeightCm,
		ImageDoc:       pet.ImageDoc,
	})
	return checkFound(result, domain.ErrPetNotFound)
}

func (r *PetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.Pet{}, "id = ?", id)
	return checkFound(result, domain.ErrPetNotFound)
}

func (r *PetRepository) AddVaccine(ctx context.Context, vaccine domain.Vaccine) error {
	return r.db.WithContext(ctx).Create(&model.Vaccine{
		PetID:        vaccine.PetID,
		Name:         vaccine.Name,
		VaccinatedAt: vaccine.VaccinatedAt,
	}).Error
}

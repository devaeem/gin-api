package usecase

import (
	"context"

	"github.com/devaeem/api/internal/domain"
	"github.com/google/uuid"
)

type PetUsecase struct {
	pets       domain.PetRepository
	users      domain.UserRepository
	categories domain.PetCategoryRepository
}

func NewPetUsecase(pets domain.PetRepository, users domain.UserRepository, categories domain.PetCategoryRepository) *PetUsecase {
	return &PetUsecase{pets: pets, users: users, categories: categories}
}

func (u *PetUsecase) Create(ctx context.Context, pet domain.Pet) error {
	if _, err := u.users.FindByID(ctx, pet.UserID); err != nil {
		return err
	}
	if _, err := u.categories.FindByID(ctx, *pet.CategoryID); err != nil {
		return err
	}
	return u.pets.Create(ctx, &pet)
}

func (u *PetUsecase) List(ctx context.Context, limit, offset int) ([]domain.PetListItem, int64, error) {
	return u.pets.List(ctx, limit, offset)
}

func (u *PetUsecase) GetByID(ctx context.Context, id uuid.UUID) (domain.Pet, error) {
	return u.pets.FindByID(ctx, id)
}

func (u *PetUsecase) Update(ctx context.Context, id uuid.UUID, pet domain.Pet) error {
	if pet.CategoryID != nil {
		if _, err := u.categories.FindByID(ctx, *pet.CategoryID); err != nil {
			return err
		}
	}
	return u.pets.Update(ctx, id, pet)
}

func (u *PetUsecase) Remove(ctx context.Context, id uuid.UUID) error {
	return u.pets.Delete(ctx, id)
}

func (u *PetUsecase) AddVaccine(ctx context.Context, vaccine domain.Vaccine) error {
	if _, err := u.pets.FindByID(ctx, vaccine.PetID); err != nil {
		return err
	}
	return u.pets.AddVaccine(ctx, vaccine)
}

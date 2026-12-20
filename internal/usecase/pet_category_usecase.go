package usecase

import (
	"context"

	"github.com/devaeem/api/internal/domain"
	"github.com/google/uuid"
)

type PetCategoryUsecase struct {
	categories domain.PetCategoryRepository
}

func NewPetCategoryUsecase(categories domain.PetCategoryRepository) *PetCategoryUsecase {
	return &PetCategoryUsecase{categories: categories}
}

func (u *PetCategoryUsecase) Create(ctx context.Context, name string) error {
	return u.categories.Create(ctx, name)
}

func (u *PetCategoryUsecase) List(ctx context.Context) ([]domain.PetCategory, error) {
	return u.categories.List(ctx)
}

func (u *PetCategoryUsecase) Update(ctx context.Context, id uuid.UUID, name string) error {
	return u.categories.Update(ctx, id, name)
}

func (u *PetCategoryUsecase) Remove(ctx context.Context, id uuid.UUID) error {
	return u.categories.Delete(ctx, id)
}

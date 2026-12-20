package domain

import (
	"context"

	"github.com/google/uuid"
)

type PetCategory struct {
	ID   uuid.UUID
	Name string
}

type PetCategoryRepository interface {
	Create(ctx context.Context, name string) error
	List(ctx context.Context) ([]PetCategory, error)
	FindByID(ctx context.Context, id uuid.UUID) (PetCategory, error)
	Update(ctx context.Context, id uuid.UUID, name string) error
	Delete(ctx context.Context, id uuid.UUID) error
}

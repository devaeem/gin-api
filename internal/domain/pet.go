package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Pet struct {
	ID        uuid.UUID
	Name      string
	UserID    uuid.UUID
	User      User
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PetListItem struct {
	ID        uuid.UUID
	Name      string
	UserName  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PetRepository interface {
	Create(ctx context.Context, pet *Pet) error
	List(ctx context.Context, limit, offset int) ([]PetListItem, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (Pet, error)
	Update(ctx context.Context, id uuid.UUID, name string) error
	Delete(ctx context.Context, id uuid.UUID) error
}

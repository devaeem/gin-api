package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Pet struct {
	ID             uuid.UUID
	Name           string
	CategoryID     *uuid.UUID
	Category       *PetCategory
	Breed          string
	BirthDate      *time.Time
	ChronicDisease string
	Medication     string
	Description    string
	WeightKg       *float64
	HeightCm       *float64
	ImageDoc       string
	Vaccines       []Vaccine
	UserID         uuid.UUID
	User           User
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PetListItem struct {
	ID           uuid.UUID
	Name         string
	CategoryName string
	Breed        string
	BirthDate    *time.Time
	UserName     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type PetRepository interface {
	Create(ctx context.Context, pet *Pet) error
	List(ctx context.Context, limit, offset int) ([]PetListItem, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (Pet, error)
	Update(ctx context.Context, id uuid.UUID, pet Pet) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddVaccine(ctx context.Context, vaccine Vaccine) error
}

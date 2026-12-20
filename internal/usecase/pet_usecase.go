package usecase

import (
	"context"

	"github.com/devaeem/api/internal/domain"
	"github.com/google/uuid"
)

type PetUsecase struct {
	pets  domain.PetRepository
	users domain.UserRepository
}

func NewPetUsecase(pets domain.PetRepository, users domain.UserRepository) *PetUsecase {
	return &PetUsecase{pets: pets, users: users}
}

func (u *PetUsecase) Create(ctx context.Context, name string, userID uuid.UUID) error {
	user, err := u.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	return u.pets.Create(ctx, &domain.Pet{Name: name, UserID: user.ID})
}

func (u *PetUsecase) List(ctx context.Context, limit, offset int) ([]domain.PetListItem, int64, error) {
	return u.pets.List(ctx, limit, offset)
}

func (u *PetUsecase) GetByID(ctx context.Context, id uuid.UUID) (domain.Pet, error) {
	return u.pets.FindByID(ctx, id)
}

func (u *PetUsecase) Update(ctx context.Context, id uuid.UUID, name string) error {
	return u.pets.Update(ctx, id, name)
}

func (u *PetUsecase) Remove(ctx context.Context, id uuid.UUID) error {
	return u.pets.Delete(ctx, id)
}

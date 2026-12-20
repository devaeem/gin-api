package handler

import (
	"time"

	"github.com/devaeem/api/internal/domain"
	"github.com/google/uuid"
)

type petResponse struct {
	ID        uuid.UUID    `json:"id"`
	Name      string       `json:"name"`
	UserID    uuid.UUID    `json:"user_id"`
	User      userResponse `json:"user"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type petListResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	UserName  string    `json:"user_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newPetResponse(pet domain.Pet) petResponse {
	return petResponse{
		ID:        pet.ID,
		Name:      pet.Name,
		UserID:    pet.UserID,
		User:      newUserResponse(pet.User),
		CreatedAt: pet.CreatedAt,
		UpdatedAt: pet.UpdatedAt,
	}
}

func newPetListResponse(pets []domain.PetListItem) []petListResponse {
	items := []petListResponse{}
	for _, pet := range pets {
		items = append(items, petListResponse(pet))
	}
	return items
}

package handler

import (
	"time"

	"github.com/devaeem/api/internal/domain"
	"github.com/google/uuid"
)

type petResponse struct {
	ID             uuid.UUID            `json:"id"`
	Name           string               `json:"name"`
	Category       *petCategoryResponse `json:"category"`
	Breed          string               `json:"breed"`
	BirthDate      *string              `json:"birth_date"`
	ChronicDisease string               `json:"chronic_disease"`
	Medication     string               `json:"medication"`
	Description    string               `json:"description"`
	WeightKg       *float64             `json:"weight_kg"`
	HeightCm       *float64             `json:"height_cm"`
	ImageDoc       string               `json:"image_doc"`
	Vaccines       []vaccineResponse    `json:"vaccines"`
	UserID         uuid.UUID            `json:"user_id"`
	User           userResponse         `json:"user"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

type vaccineResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	VaccinatedAt string    `json:"vaccinated_at"`
}

type petListResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	CategoryName string    `json:"category_name"`
	Breed        string    `json:"breed"`
	BirthDate    *string   `json:"birth_date"`
	UserName     string    `json:"user_name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func newPetResponse(pet domain.Pet) petResponse {
	vaccines := []vaccineResponse{}
	for _, vaccine := range pet.Vaccines {
		vaccines = append(vaccines, vaccineResponse{
			ID:           vaccine.ID,
			Name:         vaccine.Name,
			VaccinatedAt: vaccine.VaccinatedAt.Format(dateLayout),
		})
	}

	return petResponse{
		ID:             pet.ID,
		Name:           pet.Name,
		Category:       (*petCategoryResponse)(pet.Category),
		Breed:          pet.Breed,
		BirthDate:      formatDate(pet.BirthDate),
		ChronicDisease: pet.ChronicDisease,
		Medication:     pet.Medication,
		Description:    pet.Description,
		WeightKg:       pet.WeightKg,
		HeightCm:       pet.HeightCm,
		ImageDoc:       pet.ImageDoc,
		Vaccines:       vaccines,
		UserID:         pet.UserID,
		User:           newUserResponse(pet.User),
		CreatedAt:      pet.CreatedAt,
		UpdatedAt:      pet.UpdatedAt,
	}
}

func newPetListResponse(pets []domain.PetListItem) []petListResponse {
	items := []petListResponse{}
	for _, pet := range pets {
		items = append(items, petListResponse{
			ID:           pet.ID,
			Name:         pet.Name,
			CategoryName: pet.CategoryName,
			Breed:        pet.Breed,
			BirthDate:    formatDate(pet.BirthDate),
			UserName:     pet.UserName,
			CreatedAt:    pet.CreatedAt,
			UpdatedAt:    pet.UpdatedAt,
		})
	}
	return items
}

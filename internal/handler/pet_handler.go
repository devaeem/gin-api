package handler

import (
	"errors"
	"log"

	"github.com/devaeem/api/internal/domain"
	"github.com/devaeem/api/internal/pkg/pagination"
	"github.com/devaeem/api/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PetHandler struct {
	pets *usecase.PetUsecase
}

func NewPetHandler(pets *usecase.PetUsecase) *PetHandler {
	return &PetHandler{pets: pets}
}

type createPetRequest struct {
	Name           string    `json:"name" binding:"required"`
	UserID         uuid.UUID `json:"user_id" binding:"required"`
	CategoryID     uuid.UUID `json:"category_id" binding:"required"`
	Breed          string    `json:"breed"`
	BirthDate      string    `json:"birth_date" binding:"omitempty,datetime=2006-01-02"`
	ChronicDisease string    `json:"chronic_disease"`
	Medication     string    `json:"medication"`
	Description    string    `json:"description"`
	WeightKg       *float64  `json:"weight_kg" binding:"omitempty,gt=0,lte=9999"`
	HeightCm       *float64  `json:"height_cm" binding:"omitempty,gt=0,lte=9999"`
	ImageDoc       string    `json:"image_doc"`
}

type updatePetRequest struct {
	Name           string     `json:"name"`
	CategoryID     *uuid.UUID `json:"category_id"`
	Breed          string     `json:"breed"`
	BirthDate      string     `json:"birth_date" binding:"omitempty,datetime=2006-01-02"`
	ChronicDisease string     `json:"chronic_disease"`
	Medication     string     `json:"medication"`
	Description    string     `json:"description"`
	WeightKg       *float64   `json:"weight_kg" binding:"omitempty,gt=0,lte=9999"`
	HeightCm       *float64   `json:"height_cm" binding:"omitempty,gt=0,lte=9999"`
	ImageDoc       string     `json:"image_doc"`
}

type addVaccineRequest struct {
	Name         string `json:"name" binding:"required"`
	VaccinatedAt string `json:"vaccinated_at" binding:"required,datetime=2006-01-02"`
}

func (h *PetHandler) Create(c *gin.Context) {
	var petData createPetRequest
	if err := c.ShouldBindJSON(&petData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.pets.Create(c.Request.Context(), domain.Pet{
		Name:           petData.Name,
		UserID:         petData.UserID,
		CategoryID:     &petData.CategoryID,
		Breed:          petData.Breed,
		BirthDate:      parseDate(petData.BirthDate),
		ChronicDisease: petData.ChronicDisease,
		Medication:     petData.Medication,
		Description:    petData.Description,
		WeightKg:       petData.WeightKg,
		HeightCm:       petData.HeightCm,
		ImageDoc:       petData.ImageDoc,
	})
	if errors.Is(err, domain.ErrUserNotFound) {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	if errors.Is(err, domain.ErrPetCategoryNotFound) {
		c.JSON(404, gin.H{"error": "pet category not found"})
		return
	}
	if err != nil {
		log.Printf("create pet: %v", err)
		c.JSON(500, gin.H{"error": "failed to create pet"})
		return
	}

	c.JSON(201, gin.H{"message": "Create pet success"})
}

func (h *PetHandler) List(c *gin.Context) {
	paging := pagination.New(c)

	pets, total, err := h.pets.List(c.Request.Context(), paging.Limit, paging.Offset())
	if err != nil {
		log.Printf("list pets: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch pets"})
		return
	}

	paging.Total = total
	c.JSON(200, gin.H{
		"data": newPetListResponse(pets),
		"meta": paging,
	})
}

func (h *PetHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid pet id"})
		return
	}

	pet, err := h.pets.GetByID(c.Request.Context(), id)
	if errors.Is(err, domain.ErrPetNotFound) {
		c.JSON(404, gin.H{"error": "pet not found"})
		return
	}
	if err != nil {
		log.Printf("get pet: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch pet"})
		return
	}

	c.JSON(200, gin.H{"data": newPetResponse(pet)})
}

func (h *PetHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid pet id"})
		return
	}

	var petData updatePetRequest
	if err := c.ShouldBindJSON(&petData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err = h.pets.Update(c.Request.Context(), id, domain.Pet{
		Name:           petData.Name,
		CategoryID:     petData.CategoryID,
		Breed:          petData.Breed,
		BirthDate:      parseDate(petData.BirthDate),
		ChronicDisease: petData.ChronicDisease,
		Medication:     petData.Medication,
		Description:    petData.Description,
		WeightKg:       petData.WeightKg,
		HeightCm:       petData.HeightCm,
		ImageDoc:       petData.ImageDoc,
	})
	if errors.Is(err, domain.ErrPetCategoryNotFound) {
		c.JSON(404, gin.H{"error": "pet category not found"})
		return
	}
	if errors.Is(err, domain.ErrPetNotFound) {
		c.JSON(404, gin.H{"error": "pet not found"})
		return
	}
	if err != nil {
		log.Printf("update pet: %v", err)
		c.JSON(500, gin.H{"error": "failed to update pet"})
		return
	}

	c.JSON(200, gin.H{"message": "Updated"})
}

func (h *PetHandler) Remove(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid pet id"})
		return
	}

	err = h.pets.Remove(c.Request.Context(), id)
	if errors.Is(err, domain.ErrPetNotFound) {
		c.JSON(404, gin.H{"error": "pet not found"})
		return
	}
	if err != nil {
		log.Printf("remove pet: %v", err)
		c.JSON(500, gin.H{"error": "failed to delete pet"})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted"})
}

func (h *PetHandler) AddVaccine(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid pet id"})
		return
	}

	var vaccineData addVaccineRequest
	if err := c.ShouldBindJSON(&vaccineData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err = h.pets.AddVaccine(c.Request.Context(), domain.Vaccine{
		PetID:        id,
		Name:         vaccineData.Name,
		VaccinatedAt: *parseDate(vaccineData.VaccinatedAt),
	})
	if errors.Is(err, domain.ErrPetNotFound) {
		c.JSON(404, gin.H{"error": "pet not found"})
		return
	}
	if err != nil {
		log.Printf("add vaccine: %v", err)
		c.JSON(500, gin.H{"error": "failed to add vaccine"})
		return
	}

	c.JSON(201, gin.H{"message": "Add vaccine success"})
}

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
	Name   string    `json:"name" binding:"required"`
	UserID uuid.UUID `json:"user_id" binding:"required"`
}

type updatePetRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *PetHandler) Create(c *gin.Context) {
	var petData createPetRequest
	if err := c.ShouldBindJSON(&petData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.pets.Create(c.Request.Context(), petData.Name, petData.UserID)
	if errors.Is(err, domain.ErrUserNotFound) {
		c.JSON(404, gin.H{"error": "user not found"})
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

	err = h.pets.Update(c.Request.Context(), id, petData.Name)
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

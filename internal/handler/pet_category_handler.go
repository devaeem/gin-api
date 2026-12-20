package handler

import (
	"errors"
	"log"

	"github.com/devaeem/api/internal/domain"
	"github.com/devaeem/api/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PetCategoryHandler struct {
	categories *usecase.PetCategoryUsecase
}

func NewPetCategoryHandler(categories *usecase.PetCategoryUsecase) *PetCategoryHandler {
	return &PetCategoryHandler{categories: categories}
}

type petCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

type petCategoryResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func (h *PetCategoryHandler) Create(c *gin.Context) {
	var categoryData petCategoryRequest
	if err := c.ShouldBindJSON(&categoryData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.categories.Create(c.Request.Context(), categoryData.Name)
	if errors.Is(err, domain.ErrPetCategoryExists) {
		c.JSON(409, gin.H{"error": "pet category already exists"})
		return
	}
	if err != nil {
		log.Printf("create pet category: %v", err)
		c.JSON(500, gin.H{"error": "failed to create pet category"})
		return
	}

	c.JSON(201, gin.H{"message": "Create pet category success"})
}

func (h *PetCategoryHandler) List(c *gin.Context) {
	categories, err := h.categories.List(c.Request.Context())
	if err != nil {
		log.Printf("list pet categories: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch pet categories"})
		return
	}

	items := []petCategoryResponse{}
	for _, category := range categories {
		items = append(items, petCategoryResponse(category))
	}
	c.JSON(200, gin.H{"data": items})
}

func (h *PetCategoryHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid pet category id"})
		return
	}

	var categoryData petCategoryRequest
	if err := c.ShouldBindJSON(&categoryData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err = h.categories.Update(c.Request.Context(), id, categoryData.Name)
	if errors.Is(err, domain.ErrPetCategoryNotFound) {
		c.JSON(404, gin.H{"error": "pet category not found"})
		return
	}
	if errors.Is(err, domain.ErrPetCategoryExists) {
		c.JSON(409, gin.H{"error": "pet category already exists"})
		return
	}
	if err != nil {
		log.Printf("update pet category: %v", err)
		c.JSON(500, gin.H{"error": "failed to update pet category"})
		return
	}

	c.JSON(200, gin.H{"message": "Updated"})
}

func (h *PetCategoryHandler) Remove(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid pet category id"})
		return
	}

	err = h.categories.Remove(c.Request.Context(), id)
	if errors.Is(err, domain.ErrPetCategoryNotFound) {
		c.JSON(404, gin.H{"error": "pet category not found"})
		return
	}
	if errors.Is(err, domain.ErrPetCategoryInUse) {
		c.JSON(409, gin.H{"error": "pet category is in use"})
		return
	}
	if err != nil {
		log.Printf("remove pet category: %v", err)
		c.JSON(500, gin.H{"error": "failed to delete pet category"})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted"})
}

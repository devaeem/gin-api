package handler

import (
	"errors"
	"log"
	"time"

	"github.com/devaeem/api/internal/model"
	"github.com/devaeem/api/internal/pkg/pagination"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PetHandler struct {
	db *gorm.DB
}

func NewPetHandler(db *gorm.DB) *PetHandler {
	return &PetHandler{db: db}
}

type createPetRequest struct {
	Name   string    `json:"name" binding:"required"`
	UserID uuid.UUID `json:"user_id" binding:"required"`
}

type updatePetRequest struct {
	Name string `json:"name" binding:"required"`
}

type petListItem struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	UserName  string    `json:"user_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (h *PetHandler) Create(c *gin.Context) {
	var petData createPetRequest
	if err := c.ShouldBindJSON(&petData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	user, err := findUser(h.db.WithContext(c.Request.Context()), petData.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		log.Printf("get pet owner: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch user"})
		return
	}

	pet := model.Pet{
		Name:   petData.Name,
		UserID: user.ID,
	}
	if err := h.db.WithContext(c.Request.Context()).Create(&pet).Error; err != nil {
		log.Printf("create pet: %v", err)
		c.JSON(500, gin.H{"error": "failed to create pet"})
		return
	}

	c.JSON(201, gin.H{"message": "Create pet success"})
}

func (h *PetHandler) List(c *gin.Context) {
	pets := []petListItem{}
	paging := pagination.New(c)

	query := h.db.WithContext(c.Request.Context()).Model(&model.Pet{}).Count(&paging.Total)
	err := query.Select("pets.*, users.full_name AS user_name").
		Joins("JOIN users ON users.id = pets.user_id").
		Order("pets.created_at DESC, pets.id").
		Limit(paging.Limit).Offset(paging.Offset()).
		Find(&pets).Error
	if err != nil {
		log.Printf("list pets: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch pets"})
		return
	}

	c.JSON(200, gin.H{
		"data": pets,
		"meta": paging,
	})
}

func (h *PetHandler) GetByID(c *gin.Context) {
	var pet model.Pet

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid pet id"})
		return
	}

	err = h.db.WithContext(c.Request.Context()).Preload("User").First(&pet, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": "pet not found"})
		return
	}
	if err != nil {
		log.Printf("get pet: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch pet"})
		return
	}

	c.JSON(200, gin.H{"data": pet})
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

	result := h.db.WithContext(c.Request.Context()).Model(&model.Pet{}).
		Where("id = ?", id).
		Update("name", petData.Name)
	if result.Error != nil {
		log.Printf("update pet: %v", result.Error)
		c.JSON(500, gin.H{"error": "failed to update pet"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "pet not found"})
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

	result := h.db.WithContext(c.Request.Context()).Delete(&model.Pet{}, "id = ?", id)
	if result.Error != nil {
		log.Printf("remove pet: %v", result.Error)
		c.JSON(500, gin.H{"error": "failed to delete pet"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "pet not found"})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted"})
}

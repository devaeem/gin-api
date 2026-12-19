package handler

import (
	"errors"
	"log"
	"strings"

	"github.com/devaeem/api/internal/model"
	"github.com/devaeem/api/internal/pkg/pagination"
	"github.com/devaeem/api/internal/pkg/password"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserHandler struct {
	db *gorm.DB
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{db: db}
}

type createUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name" binding:"required"`
	Phone    string `json:"phone"`
}

type updateUserRequest struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

type changePasswordRequest struct {
	Password string `json:"password" binding:"required,min=8"`
}

func (h *UserHandler) Create(c *gin.Context) {
	var userData createUserRequest
	if err := c.ShouldBindJSON(&userData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	hash, err := password.Hash(userData.Password)
	if err != nil {
		log.Printf("hash password: %v", err)
		c.JSON(400, gin.H{"error": "failed to encrypt password"})
		return
	}

	user := model.User{
		Email:    strings.ToLower(userData.Email),
		Password: hash,
		FullName: userData.FullName,
		Phone:    userData.Phone,
	}
	err = h.db.WithContext(c.Request.Context()).Create(&user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		c.JSON(409, gin.H{"error": "email already exists"})
		return
	}
	if err != nil {
		log.Printf("create user: %v", err)
		c.JSON(500, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(201, gin.H{"data": user})
}

func (h *UserHandler) List(c *gin.Context) {
	var users []model.User
	paging := pagination.New(c)

	query := h.db.WithContext(c.Request.Context()).Model(&model.User{}).Count(&paging.Total)
	err := query.Order("created_at DESC, id").Limit(paging.Limit).Offset(paging.Offset()).Find(&users).Error
	if err != nil {
		log.Printf("list users: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch users"})
		return
	}

	c.JSON(200, gin.H{
		"data": users,
		"meta": paging,
	})
}

func findUser(db *gorm.DB, id uuid.UUID) (model.User, error) {
	var user model.User
	err := db.First(&user, "id = ?", id).Error
	return user, err
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	user, err := findUser(h.db.WithContext(c.Request.Context()), id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		log.Printf("get user: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch user"})
		return
	}

	c.JSON(200, gin.H{"data": user})
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	var userData updateUserRequest
	if err := c.ShouldBindJSON(&userData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	result := h.db.WithContext(c.Request.Context()).Where("id = ?", id).Updates(&model.User{
		FullName: userData.FullName,
		Phone:    userData.Phone,
	})
	if result.Error != nil {
		log.Printf("update user: %v", result.Error)
		c.JSON(500, gin.H{"error": "failed to update user"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}

	c.JSON(200, gin.H{"message": "Updated"})
}

func (h *UserHandler) Remove(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	result := h.db.WithContext(c.Request.Context()).Delete(&model.User{}, "id = ?", id)

	if result.Error != nil {
		log.Printf("remove user: %v", result.Error)
		c.JSON(500, gin.H{"error": "failed to delete user"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted"})
}

func (h *UserHandler) Restore(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	result := h.db.WithContext(c.Request.Context()).Unscoped().Model(&model.User{}).
		Where("id = ? AND deleted_at IS NOT NULL", id).
		Update("deleted_at", nil)
	if result.Error != nil {
		log.Printf("restore user: %v", result.Error)
		c.JSON(500, gin.H{"error": "failed to restore user"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "deleted user not found"})
		return
	}

	c.JSON(200, gin.H{"message": "Restored"})
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	var userData changePasswordRequest
	if err := c.ShouldBindJSON(&userData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	hash, err := password.Hash(userData.Password)
	if err != nil {
		log.Printf("hash password: %v", err)
		c.JSON(400, gin.H{"error": "failed to encrypt password"})
		return
	}

	result := h.db.WithContext(c.Request.Context()).Model(&model.User{}).
		Where("id = ?", id).
		Update("password", hash)
	if result.Error != nil {
		log.Printf("change password: %v", result.Error)
		c.JSON(500, gin.H{"error": "failed to change password"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}

	c.JSON(200, gin.H{"message": "Password changed"})
}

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

type UserHandler struct {
	users *usecase.UserUsecase
}

func NewUserHandler(users *usecase.UserUsecase) *UserHandler {
	return &UserHandler{users: users}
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

	user := domain.User{
		Email:    userData.Email,
		Password: userData.Password,
		FullName: userData.FullName,
		Phone:    userData.Phone,
	}
	err := h.users.Create(c.Request.Context(), &user)
	if errors.Is(err, domain.ErrEncryptPassword) {
		log.Printf("hash password: %v", err)
		c.JSON(400, gin.H{"error": "failed to encrypt password"})
		return
	}
	if errors.Is(err, domain.ErrEmailExists) {
		c.JSON(409, gin.H{"error": "email already exists"})
		return
	}
	if err != nil {
		log.Printf("create user: %v", err)
		c.JSON(500, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(201, gin.H{"data": newUserResponse(user)})
}

func (h *UserHandler) List(c *gin.Context) {
	paging := pagination.New(c)

	users, total, err := h.users.List(c.Request.Context(), paging.Limit, paging.Offset())
	if err != nil {
		log.Printf("list users: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch users"})
		return
	}

	paging.Total = total
	c.JSON(200, gin.H{
		"data": newUserListResponse(users),
		"meta": paging,
	})
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	user, err := h.users.GetByID(c.Request.Context(), id)
	if errors.Is(err, domain.ErrUserNotFound) {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		log.Printf("get user: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch user"})
		return
	}

	c.JSON(200, gin.H{"data": newUserResponse(user)})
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

	err = h.users.Update(c.Request.Context(), id, userData.FullName, userData.Phone)
	if errors.Is(err, domain.ErrUserNotFound) {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		log.Printf("update user: %v", err)
		c.JSON(500, gin.H{"error": "failed to update user"})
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

	err = h.users.Remove(c.Request.Context(), id)
	if errors.Is(err, domain.ErrUserNotFound) {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		log.Printf("remove user: %v", err)
		c.JSON(500, gin.H{"error": "failed to delete user"})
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

	err = h.users.Restore(c.Request.Context(), id)
	if errors.Is(err, domain.ErrUserNotFound) {
		c.JSON(404, gin.H{"error": "deleted user not found"})
		return
	}
	if err != nil {
		log.Printf("restore user: %v", err)
		c.JSON(500, gin.H{"error": "failed to restore user"})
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

	err = h.users.ChangePassword(c.Request.Context(), id, userData.Password)
	if errors.Is(err, domain.ErrEncryptPassword) {
		log.Printf("hash password: %v", err)
		c.JSON(400, gin.H{"error": "failed to encrypt password"})
		return
	}
	if errors.Is(err, domain.ErrUserNotFound) {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		log.Printf("change password: %v", err)
		c.JSON(500, gin.H{"error": "failed to change password"})
		return
	}

	c.JSON(200, gin.H{"message": "Password changed"})
}

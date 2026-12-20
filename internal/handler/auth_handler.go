package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/devaeem/api/internal/config"
	"github.com/devaeem/api/internal/model"
	"github.com/devaeem/api/internal/pkg/password"
	"github.com/devaeem/api/internal/pkg/token"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db  *gorm.DB
	cfg *config.AppConfig
}

func NewAuthHandler(db *gorm.DB, cfg *config.AppConfig) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var loginData loginRequest
	if err := c.ShouldBindJSON(&loginData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var user model.User
	err := h.db.WithContext(c.Request.Context()).First(&user, "email = ?", strings.ToLower(loginData.Email)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(401, gin.H{"error": "invalid email or password"})
		return
	}
	if err != nil {
		log.Printf("login: %v", err)
		c.JSON(500, gin.H{"error": "failed to login"})
		return
	}

	if !password.Verify(loginData.Password, user.Password) {
		c.JSON(401, gin.H{"error": "invalid email or password"})
		return
	}

	accessToken, err := token.Create(user.ID, h.cfg.JWTSecret, h.cfg.JWTExpire)
	if err != nil {
		log.Printf("create token: %v", err)
		c.JSON(500, gin.H{"error": "failed to login"})
		return
	}

	maxAge := int(h.cfg.JWTExpire.Seconds())
	secure := strings.HasPrefix(h.cfg.CORS, "https://")
	httpOnly := true
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("access_token", accessToken, maxAge, "/", "", secure, httpOnly)

	c.JSON(200, gin.H{"message": "Login successful"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	id, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	user, err := findUser(h.db.WithContext(c.Request.Context()), id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}
	if err != nil {
		log.Printf("get profile: %v", err)
		c.JSON(500, gin.H{"error": "failed to fetch profile"})
		return
	}

	c.JSON(200, gin.H{"data": user})
}

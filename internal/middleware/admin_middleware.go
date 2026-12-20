package middleware

import (
	"errors"
	"log"

	"github.com/devaeem/api/internal/domain"
	"github.com/devaeem/api/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func AdminOnly(users *usecase.UserUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.GetString("user_id"))
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}

		user, err := users.GetByID(c.Request.Context(), id)
		if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
			log.Printf("check admin: %v", err)
			c.AbortWithStatusJSON(500, gin.H{"error": "failed to check permission"})
			return
		}

		if !user.IsAdmin() {
			c.AbortWithStatusJSON(403, gin.H{"error": "admin only"})
			return
		}

		c.Next()
	}
}

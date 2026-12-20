package middleware

import (
	"errors"
	"log"

	"github.com/devaeem/api/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AdminOnly(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user model.User
		err := db.WithContext(c.Request.Context()).First(&user, "id = ?", c.GetString("user_id")).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("check admin: %v", err)
			c.AbortWithStatusJSON(500, gin.H{"error": "failed to check permission"})
			return
		}

		if user.Role != model.RoleAdmin {
			c.AbortWithStatusJSON(403, gin.H{"error": "admin only"})
			return
		}

		c.Next()
	}
}

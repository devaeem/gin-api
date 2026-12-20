package middleware

import (
	"github.com/devaeem/api/internal/pkg/token"
	"github.com/gin-gonic/gin"
)

func Protect(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, err := c.Cookie("access_token")
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}

		userID, err := token.Verify(accessToken, jwtSecret)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}

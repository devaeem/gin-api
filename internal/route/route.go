package route

import (
	"github.com/devaeem/api/internal/config"
	"github.com/devaeem/api/internal/handler"
	"github.com/devaeem/api/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(app *gin.Engine, db *gorm.DB, cfg *config.AppConfig) {
	v1 := app.Group("/api/v1")

	v1.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	auth := handler.NewAuthHandler(db, cfg)
	v1.POST("/auth/login", auth.Login)

	user := handler.NewUserHandler(db)

	protected := v1.Group("", middleware.Protect(cfg.JWTSecret))
	adminOnly := middleware.AdminOnly(db)

	protected.GET("/auth/me", auth.Me)

	protected.GET("/users", user.List)
	protected.POST("/users", user.Create)
	protected.GET("/users/:id", user.GetByID)
	protected.PATCH("/users/:id", user.Update)
	protected.DELETE("/users/:id", adminOnly, user.Remove)
	protected.PATCH("/users/:id/restore", adminOnly, user.Restore)
	protected.PATCH("/users/:id/password", user.ChangePassword)

	pet := handler.NewPetHandler(db)
	protected.POST("/pets", pet.Create)
	protected.GET("/pets", pet.List)
	protected.GET("/pets/:id", pet.GetByID)
	protected.PATCH("/pets/:id", pet.Update)
	protected.DELETE("/pets/:id", adminOnly, pet.Remove)
}

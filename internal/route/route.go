package route

import (
	"github.com/devaeem/api/internal/handler"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(app *gin.Engine, db *gorm.DB) {
	v1 := app.Group("/api/v1")

	v1.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	user := handler.NewUserHandler(db)
	v1.POST("/users", user.Create)
	v1.GET("/users", user.List)
	v1.GET("/users/:id", user.GetByID)
	v1.PATCH("/users/:id", user.Update)
	v1.DELETE("/users/:id", user.Remove)
	v1.PATCH("/users/:id/restore", user.Restore)
	v1.PATCH("/users/:id/password", user.ChangePassword)

	pet := handler.NewPetHandler(db)
	v1.POST("/pets", pet.Create)
	v1.GET("/pets", pet.List)
	v1.GET("/pets/:id", pet.GetByID)
	v1.PATCH("/pets/:id", pet.Update)
	v1.DELETE("/pets/:id", pet.Remove)
}

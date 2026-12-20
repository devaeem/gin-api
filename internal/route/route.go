package route

import (
	"github.com/devaeem/api/internal/config"
	"github.com/devaeem/api/internal/handler"
	"github.com/devaeem/api/internal/middleware"
	"github.com/devaeem/api/internal/repository"
	"github.com/devaeem/api/internal/usecase"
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

	userRepository := repository.NewUserRepository(db)
	petRepository := repository.NewPetRepository(db)
	petCategoryRepository := repository.NewPetCategoryRepository(db)

	authUsecase := usecase.NewAuthUsecase(userRepository, cfg.JWTSecret, cfg.JWTExpire)
	userUsecase := usecase.NewUserUsecase(userRepository)
	petUsecase := usecase.NewPetUsecase(petRepository, userRepository, petCategoryRepository)
	petCategoryUsecase := usecase.NewPetCategoryUsecase(petCategoryRepository)

	auth := handler.NewAuthHandler(authUsecase, cfg)
	v1.POST("/auth/login", auth.Login)

	user := handler.NewUserHandler(userUsecase)

	protected := v1.Group("", middleware.Protect(cfg.JWTSecret))
	adminOnly := middleware.AdminOnly(userUsecase)

	protected.GET("/auth/me", auth.Me)

	protected.GET("/users", user.List)
	protected.POST("/users", user.Create)
	protected.GET("/users/:id", user.GetByID)
	protected.PATCH("/users/:id", user.Update)
	protected.DELETE("/users/:id", adminOnly, user.Remove)
	protected.PATCH("/users/:id/restore", adminOnly, user.Restore)
	protected.PATCH("/users/:id/password", user.ChangePassword)

	pet := handler.NewPetHandler(petUsecase)
	protected.POST("/pets", pet.Create)
	protected.GET("/pets", pet.List)
	protected.GET("/pets/:id", pet.GetByID)
	protected.PATCH("/pets/:id", pet.Update)
	protected.DELETE("/pets/:id", adminOnly, pet.Remove)
	protected.POST("/pets/:id/vaccines", pet.AddVaccine)

	petCategory := handler.NewPetCategoryHandler(petCategoryUsecase)
	protected.POST("/pet-categories", petCategory.Create)
	protected.GET("/pet-categories", petCategory.List)
	protected.PATCH("/pet-categories/:id", petCategory.Update)
	protected.DELETE("/pet-categories/:id", adminOnly, petCategory.Remove)
}

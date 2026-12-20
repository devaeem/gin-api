package main

import (
	"log"

	"github.com/devaeem/api/internal/config"
	"github.com/devaeem/api/internal/database"
	"github.com/devaeem/api/internal/model"
	"github.com/devaeem/api/internal/route"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	_ = godotenv.Load()
	cfgAPP := config.LoadAppConfig()

	if cfgAPP.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	database, err := database.DBConnect(cfgAPP)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	if err := database.AutoMigrate(
		&model.User{}, &model.PetCategory{}, &model.Pet{}, &model.Vaccine{},
	); err != nil {
		log.Fatal("migrate failed:", err)
	}
	app := gin.Default()
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfgAPP.CORS},
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
	route.Setup(app, database, cfgAPP)
	app.Run(":" + cfgAPP.Port)
}

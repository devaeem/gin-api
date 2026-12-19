package main

import (
	"log"

	"github.com/devaeem/api/internal/config"
	"github.com/devaeem/api/internal/database"
	"github.com/devaeem/api/internal/model"
	"github.com/devaeem/api/internal/route"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	_ = godotenv.Load()
	cfgAPP := config.LoadAppConfig()

	database, err := database.DBConnect(cfgAPP)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	if err := database.AutoMigrate(
		&model.User{}, &model.Pet{},
	); err != nil {
		log.Fatal("migrate failed:", err)
	}
	app := gin.Default()
	route.Setup(app, database)
	app.Run(":" + cfgAPP.Port)
}

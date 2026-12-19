package main

import (
	"log"

	"github.com/devaeem/api/internal/config"
	"github.com/devaeem/api/internal/database"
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

	_ = database
	app := gin.Default()
	app.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	app.Run(":" + cfgAPP.Port)
}

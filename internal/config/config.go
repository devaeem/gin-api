package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type AppCofig struct {
	Port string
}

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(".env file not found")
	}
}

func LoadAppConfig() *AppCofig {
	return &AppCofig{
		Port: os.Getenv("PORT"),
	}
}

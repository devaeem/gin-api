package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type AppCofig struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(".env file not found")
	}
}

func LoadAppConfig() *AppCofig {
	return &AppCofig{
		Port:       os.Getenv("PORT"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
	}
}

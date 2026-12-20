package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	JWTExpire  time.Duration
	CORS       string
}

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(".env file not found")
	}
}

func LoadAppConfig() *AppConfig {
	jwtExpire, err := time.ParseDuration(os.Getenv("JWT_EXPIRE"))
	if err != nil || jwtExpire <= 0 {
		log.Fatal("JWT_EXPIRE is invalid, example: 8h")
	}

	return &AppConfig{
		Port:       os.Getenv("PORT"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
		JWTExpire:  jwtExpire,
		CORS:       os.Getenv("CORS"),
	}
}

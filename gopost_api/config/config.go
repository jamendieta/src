package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	JWTSecret   string
	DatabaseURL string
}

var AppConfig *Config

func LoadConfig() *Config {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}

	AppConfig = &Config{
		Port:        getEnv("PORT", ":8080"),
		JWTSecret:   getEnv("JWT_SECRET", "token123"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://username:password@localhost:5432/your_database_name"),
	}
	return AppConfig
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

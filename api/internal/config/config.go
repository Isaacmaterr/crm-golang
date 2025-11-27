package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort    string
	DbHost     string
	DbPort     string
	DbUser     string
	DbPass     string
	JwtSecret  string
	DbDatabase string
	Dir        string
}

func NewConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatal("No existe aquivo .env")
	}

	config := &Config{
		AppPort:    getEnv("APP_PORT", "8080"),
		DbHost:     getEnv("DB_HOST", "host.docker.internal"),
		DbPort:     getEnv("DB_PORT", "3306"),
		DbUser:     getEnv("DB_USER", "root"),
		DbDatabase: getEnv("DB_USER", "crm_go"),
		DbPass:     getEnv("DB_PASS", "password"),
		JwtSecret:  getEnv("JWT_SECRET", ""),
		Dir: func() string {
			dir, _ := os.Getwd()
			return dir
		}(),
	}
	if config.JwtSecret == "" {
		log.Fatalf("JWT_SECRET is required but not set")
	}

	return config
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

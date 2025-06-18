package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

func LoadConfig(path string) error {
	err := godotenv.Load(path)
	if err != nil {
		return err
	}

	return nil
}

func InitConfig(variable string) string {
	err := LoadConfig("./.env")
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
		return ""
	}

	portStr := os.Getenv(variable)
	if portStr == "" {
		log.Fatalf("%s environment variable is not set", variable)
		return ""
	}

	return portStr
}

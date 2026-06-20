package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {

	// ServerPort is the port number on which the server will listen.
	PORT int `json:"port"`

	DSN string `json:"dsn"`


}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT environment variable is required")
	}
	portInt, err := strconv.Atoi(port)
	if err != nil {
		log.Fatal("Invalid PORT environment variable")
	}
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		log.Fatal("DSN environment variable is required")
	}
	
	return &Config{
		DSN:  dsn,
		PORT: portInt,
	}, nil
}
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBURL string
	Port  string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	cfg := &Config{
		DBURL: os.Getenv("DB_URL"),
		Port:  os.Getenv("PORT"),
	}

	if cfg.DBURL == "" {
		log.Fatal("DB_URL is empty")
	}

	if cfg.Port == "" {
		cfg.Port = ":8080"
	}

	return cfg
}
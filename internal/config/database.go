package config

import (
	"fmt"
	"os"
)

type DatabaseConfig struct {
	URL string
}

func LoadDatabaseConfig() (DatabaseConfig, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return DatabaseConfig{}, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	return DatabaseConfig{
		URL: dbURL,
	}, nil
}

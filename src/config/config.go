package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort    string
	DatabasePath  string
	DebugMode     bool
	MaxBatchSize  int
	DefaultLimit  int
	MaxLimit      int
}

func Load() *Config {
	return &Config{
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		DatabasePath: getEnv("DATABASE_PATH", "./data/shortvideo.db"),
		DebugMode:    getEnvBool("DEBUG_MODE", false),
		MaxBatchSize: getEnvInt("MAX_BATCH_SIZE", 100),
		DefaultLimit: getEnvInt("DEFAULT_LIMIT", 20),
		MaxLimit:     getEnvInt("MAX_LIMIT", 100),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1"
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
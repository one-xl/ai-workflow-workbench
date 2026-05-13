package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort           string
	AppEnv            string
	DBDriver          string // sqlite, mysql, postgres
	DBDSN             string
	AESSecret         string
	JWTSecret         string
	LLMTimeoutSeconds int
}

func Load() Config {
	_ = godotenv.Load()
	return Config{
		AppPort:           env("APP_PORT", "8080"),
		AppEnv:            env("APP_ENV", "development"),
		DBDriver:          env("DB_DRIVER", "sqlite"),
		DBDSN:             env("DB_DSN", "workbench.db"),
		AESSecret:         env("AES_SECRET", "change-me-to-a-32-byte-secret-key"),
		JWTSecret:         env("JWT_SECRET", "jwt-secret-key-123"),
		LLMTimeoutSeconds: envInt("LLM_TIMEOUT_SECONDS", 90),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(env(key, ""))
	if err != nil {
		return fallback
	}
	return value
}

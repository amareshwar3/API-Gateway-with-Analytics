package config

import (
	"os"
)

type Config struct {
	AppPort   string
	DBUrl     string
	RedisAddr string
	JWTSecret string
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func LoadConfig() *Config {

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPass := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "apisentry")

	return &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		DBUrl: "host=" + dbHost +
			" user=" + dbUser +
			" password=" + dbPass +
			" dbname=" + dbName +
			" port=" + dbPort +
			" sslmode=disable",
		RedisAddr: getEnv("REDIS_HOST", "localhost") +
			":" + getEnv("REDIS_PORT", "6379"),
		JWTSecret: getEnv("JWT_SECRET", "supersecretkey"),
	}
}

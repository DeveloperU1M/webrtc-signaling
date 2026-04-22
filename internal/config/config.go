package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port              string
	Env               string
	MaxClientsPerRoom int
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	SecretJWT		  string
}

func Load() *Config {
	port := getEnv("PORT", "8080")
	env := getEnv("ENV", "development")

	maxClientsStr := getEnv("MAX_CLIENTS_PER_ROOM", "2")
	maxClients, _ := strconv.Atoi(maxClientsStr)

	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	redisDBStr := getEnv("REDIS_DB", "0")
	SecretJWT := getEnv("STREAMING_SECRET", "tuSecretJWTPorDefecto")
	redisDB, _ := strconv.Atoi(redisDBStr)

	return &Config{
		Port:              port,
		Env:               env,
		MaxClientsPerRoom: maxClients,
		RedisAddr:         redisAddr,
		RedisPassword:     redisPassword,
		RedisDB:           redisDB,
		SecretJWT:		  SecretJWT,
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
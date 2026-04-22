package main

import (
	"net/http"

	"webrtc-signaling/internal/config"
	"webrtc-signaling/internal/infrastructure/redis"
	"webrtc-signaling/internal/signaling"
	"webrtc-signaling/pkg/logger"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	cfg := config.Load()
	log := logger.New(cfg.Env)

	// Inicializar Redis broker
	broker, err := redis.NewRedisBroker(
		cfg.RedisAddr,
		cfg.RedisPassword,
		cfg.RedisDB,
	)
	
	if err != nil {
		log.Error("Redis failed: " + err.Error())
		return
	}
	// Crear Hub
	hub := signaling.NewHub(log, broker)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws/realtime", hub.HandleWebSocket)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Info("Signaling server starting on :" + cfg.Port)

	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Error(err.Error())
	}
}
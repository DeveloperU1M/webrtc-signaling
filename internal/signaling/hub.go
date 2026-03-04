package signaling

import (
	"sync"
	"webrtc-signaling/internal/domain"
	"webrtc-signaling/pkg/logger"

	"github.com/google/uuid"
)

type Hub struct {
	rooms      map[string]*Room
	mu         sync.Mutex
	broker     domain.MessageBroker
	log        *logger.Logger
	instanceID string
}

func NewHub(log *logger.Logger, broker domain.MessageBroker) *Hub {
	return &Hub{
		rooms:      make(map[string]*Room),
		broker:     broker,
		log:        log,
		instanceID: uuid.NewString(),
	}
}

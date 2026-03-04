package domain

type MessageBroker interface {
    Publish(roomID string, message []byte) error
    Subscribe(roomID string, handler func([]byte)) error
}
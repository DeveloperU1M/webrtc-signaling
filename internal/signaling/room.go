package signaling

import (
	"sync"
)

type Room struct {
	ID      string
	clients map[*Client]bool
	host    *Client
	lastOffer []byte
	mu      sync.Mutex
}

func NewRoom(id string) *Room {
	return &Room{
		ID:      id,
		clients: make(map[*Client]bool),
	}
}

func (r *Room) AddClient(c *Client) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Solo un host permitido
	if c.Role == "host" {
		if r.host != nil {
			return false
		}
		r.host = c
	}

	r.clients[c] = true
	return true
}

func (r *Room) RemoveClient(c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.clients, c)

	// Si el que se va era el host, liberamos el slot
	if c.Role == "host" && r.host == c {
		r.host = nil
		r.lastOffer = nil
	}
}

func (r *Room) Broadcast(sender *Client, message []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for client := range r.clients {
		if client != sender {
			select {
			case client.Send <- message:
			default:
				close(client.Send)
				delete(r.clients, client)

				// Si el que se eliminó era host, limpiar
				if client.Role == "host" && r.host == client {
					r.host = nil
					r.lastOffer = nil
				}
			}
		}
	}
}

func (r *Room) StoreOffer(message []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.lastOffer = append([]byte(nil), message...)
}

func (r *Room) LastOffer() ([]byte, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.lastOffer) == 0 {
		return nil, false
	}

	return append([]byte(nil), r.lastOffer...), true
}

func (r *Room) NotifyHostViewerJoined() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.host == nil {
		return false
	}

	select {
	case r.host.Send <- []byte(`{"type":"viewer_joined"}`):
		return true
	default:
		return false
	}
}

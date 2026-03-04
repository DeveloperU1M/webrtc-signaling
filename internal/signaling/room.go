package signaling

import (
	"sync"
)

type Room struct {
	ID      string
	clients map[*Client]bool
	host    *Client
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
				}
			}
		}
	}
}
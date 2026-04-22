package signaling

import (
	"encoding/json"
	"net/http"
	"time"
	"webrtc-signaling/internal/config"
	"webrtc-signaling/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type StreamClaims struct {
	Role string `json:"role"`
	Room string `json:"room"`
	jwt.RegisteredClaims
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {

	tokenString := r.URL.Query().Get("token")
	h.log.Info("Received connection with token: " + tokenString)
	if tokenString == "" {
		h.log.Error("missing token")
		http.Error(w, "token is required", http.StatusUnauthorized)
		return
	}
	
	jwtSecret := []byte(config.Load().SecretJWT)

    claims := &StreamClaims{}
	
    token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, jwt.ErrSignatureInvalid
        }
        return jwtSecret, nil
    })

	if err != nil || !token.Valid {
		h.log.Error("invalid token: " + err.Error())
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	// Validar issuer
	if claims.Issuer != "main-backend" {
		h.log.Error("invalid issuer")
		http.Error(w, "invalid issuer", http.StatusUnauthorized)
		return
	}

	// Validar expiración manualmente si quieres ser explícito
	if claims.ExpiresAt == nil || claims.ExpiresAt.Time.Before(time.Now()) {
		h.log.Error("token expired")
		http.Error(w, "token expired", http.StatusUnauthorized)
		return
	}

	roomID := claims.Room
	if roomID == "" {
		h.log.Error("room missing in token")
		http.Error(w, "invalid token payload", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Error("upgrade error: " + err.Error())
		return
	}

	h.mu.Lock()
	room, exists := h.rooms[roomID]
	if !exists {
		room = NewRoom(roomID)
		h.rooms[roomID] = room

		err = h.broker.Subscribe(roomID, func(message []byte) {

			var brokerMsg domain.BrokerMessage
			err := json.Unmarshal(message, &brokerMsg)
			if err != nil {
				h.log.Error("unmarshal error: " + err.Error())
				return
			}

			if brokerMsg.InstanceID == h.instanceID {
				return
			}

			if getMessageType(brokerMsg.Data) == "offer" {
				room.StoreOffer(brokerMsg.Data)
			}

			room.Broadcast(nil, brokerMsg.Data)
		})

		if err != nil {
			h.log.Error("connection redis error: " + err.Error())
			return
		}
		h.log.Info("Room created: " + roomID)
	}
	h.mu.Unlock()

	client := &Client{
		Conn:       conn,
		Room:       room,
		Send:       make(chan []byte, 256),
		Log:        h.log,
		Broker:     h.broker,
		InstanceID: h.instanceID,
		Role:       claims.Role,
	}

	if ok := room.AddClient(client); !ok {
		h.log.Info("Room full: " + roomID)
		conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(
				websocket.ClosePolicyViolation,
				"room full",
			),
			time.Now().Add(writeWait),
		)

		conn.Close()
		return
	}

	h.log.Info("Client connected to room: " + roomID)

	if claims.Role == "viewer" {
		if offer, ok := room.LastOffer(); ok {
			client.Send <- offer
			h.log.Info("Buffered offer delivered to viewer in room: " + roomID)
		}

		if room.NotifyHostViewerJoined() {
			h.log.Info("viewer_joined sent to host in room: " + roomID)
		}
	}

	go client.WritePump()
	client.ReadPump()
}

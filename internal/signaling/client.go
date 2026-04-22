package signaling

import (
	"encoding/json"
	"time"
	"webrtc-signaling/internal/domain"
	"webrtc-signaling/pkg/logger"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 1024 * 1024 // 1MB
)

type Client struct {
	Conn       *websocket.Conn
	Room       *Room
	Send       chan []byte
	Log        *logger.Logger
	Broker     domain.MessageBroker
	InstanceID string
	Role       string // "host" | "viewer"
}

func (c *Client) ReadPump() {
	defer func() {
		c.Log.Info("Client disconnected from room " + c.Room.ID)
		c.Room.RemoveClient(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			c.Log.Error("read error: " + err.Error())
			break
		}

		// Validación de rol: solo el host puede enviar "offer"
		c.Log.Info("Incoming message: " + string(message))
		msgType := getMessageType(message)
		if msgType == "offer" && c.Role != "host" {
			c.Log.Error("viewer attempted to send offer")
			c.Conn.WriteControl(
				websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "unauthorized"),
				time.Now().Add(writeWait),
			)
			return
		}

		if msgType == "offer" {
			c.Room.StoreOffer(message)
		}

		c.Log.Debug("Message received in room " + c.Room.ID)

		c.Room.Broadcast(c, message)

		brokerMsg := domain.BrokerMessage{
			InstanceID: c.InstanceID,
			Data:       message,
		}

		encoded, err := json.Marshal(brokerMsg)
		if err != nil {
			c.Log.Error("marshal error: " + err.Error())
			continue
		}

		err = c.Broker.Publish(c.Room.ID, encoded)
		if err != nil {
			c.Log.Error("broker publish error: " + err.Error())
		}
	}
}

func getMessageType(message []byte) string {
	var incoming map[string]interface{}
	if err := json.Unmarshal(message, &incoming); err != nil {
		return ""
	}

	msgType, _ := incoming["type"].(string)
	return msgType
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {

		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))

			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				c.Log.Error("write error: " + err.Error())
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

package websocket

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Omelya/crypto_opportunity_client/internal/models"
	"github.com/gorilla/websocket"
)

var (
	ErrNotConnected     = errors.New("websocket not connected")
	ErrAlreadyConnected = errors.New("already connected")
	ErrConnectionClosed = errors.New("connection closed")
)

// MessageHandler is a function that handles incoming messages
type MessageHandler func(data json.RawMessage) error

// Client represents a WebSocket client
type Client struct {
	serverURL    string
	jwtToken     string
	conn         *websocket.Conn
	handlers     map[string]MessageHandler
	isConnected  bool
	reconnect    *ReconnectManager
	heartbeat    *HeartbeatManager
	mu           sync.RWMutex
	sendChan     chan []byte
	done         chan struct{}
	onConnect    func()
	onDisconnect func(error)
}

// NewClient creates a new WebSocket client
func NewClient(serverURL, jwtToken string) *Client {
	client := &Client{
		serverURL: serverURL,
		jwtToken:  jwtToken,
		handlers:  make(map[string]MessageHandler),
		sendChan:  make(chan []byte, 256),
		done:      make(chan struct{}),
	}

	client.reconnect = NewReconnectManager(client)
	client.heartbeat = NewHeartbeatManager(client)

	return client
}

// Connect establishes WebSocket connection to server
func (c *Client) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.isConnected {
		return ErrAlreadyConnected
	}

	// Add JWT token as query parameter
	url := fmt.Sprintf("%s?token=%s", c.serverURL, c.jwtToken)

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, _, err := dialer.Dial(url, nil)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	c.conn = conn
	c.isConnected = true

	// Start goroutines for reading and writing
	go c.readPump()
	go c.writePump()
	go c.heartbeat.Start()

	log.Println("✅ WebSocket connected to server")

	if c.onConnect != nil {
		c.onConnect()
	}

	return nil
}

// Disconnect closes WebSocket connection
func (c *Client) Disconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.isConnected {
		return ErrNotConnected
	}

	c.isConnected = false
	close(c.done)

	if c.conn != nil {
		c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		c.conn.Close()
		c.conn = nil
	}

	log.Println("🔌 WebSocket disconnected")

	return nil
}

// IsConnected returns connection status
func (c *Client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.isConnected
}

// OnMessage registers a handler for specific message type
func (c *Client) OnMessage(messageType string, handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[messageType] = handler
}

// OnConnect sets callback for connection events
func (c *Client) OnConnect(callback func()) {
	c.onConnect = callback
}

// OnDisconnect sets callback for disconnection events
func (c *Client) OnDisconnect(callback func(error)) {
	c.onDisconnect = callback
}

// Send sends a message to server
func (c *Client) Send(messageType string, data interface{}) error {
	if !c.IsConnected() {
		return ErrNotConnected
	}

	msg := models.WSMessage{
		Type:      messageType,
		Data:      data,
		Timestamp: time.Now(),
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	select {
	case c.sendChan <- jsonData:
		return nil
	case <-time.After(5 * time.Second):
		return errors.New("send timeout")
	}
}

// readPump reads messages from WebSocket
func (c *Client) readPump() {
	defer func() {
		c.handleDisconnect(nil)
	}()

	for {
		select {
		case <-c.done:
			return
		default:
			_, message, err := c.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
					log.Printf("❌ WebSocket read error: %v", err)
					c.handleDisconnect(err)
				}
				return
			}

			c.handleMessage(message)
		}
	}
}

// writePump writes messages to WebSocket
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
	}()

	for {
		select {
		case <-c.done:
			return
		case message := <-c.sendChan:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("❌ WebSocket write error: %v", err)
				c.handleDisconnect(err)
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.handleDisconnect(err)
				return
			}
		}
	}
}

// handleMessage processes incoming messages
func (c *Client) handleMessage(message []byte) {
	var msg models.WSMessage
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("⚠️  Failed to parse message: %v", err)
		return
	}

	c.mu.RLock()
	handler, exists := c.handlers[msg.Type]
	c.mu.RUnlock()

	if !exists {
		log.Printf("⚠️  No handler for message type: %s", msg.Type)
		return
	}

	// Convert msg.Data to json.RawMessage
	dataBytes, err := json.Marshal(msg.Data)
	if err != nil {
		log.Printf("⚠️  Failed to marshal message data: %v", err)
		return
	}

	if err := handler(dataBytes); err != nil {
		log.Printf("⚠️  Handler error for %s: %v", msg.Type, err)
	}
}

// handleDisconnect handles disconnection
func (c *Client) handleDisconnect(err error) {
	c.mu.Lock()
	wasConnected := c.isConnected
	c.isConnected = false
	c.mu.Unlock()

	if wasConnected {
		log.Printf("🔌 Disconnected from server: %v", err)

		if c.onDisconnect != nil {
			c.onDisconnect(err)
		}

		// Try to reconnect
		c.reconnect.Start()
	}
}

// UpdateToken updates the JWT token
func (c *Client) UpdateToken(newToken string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.jwtToken = newToken
}

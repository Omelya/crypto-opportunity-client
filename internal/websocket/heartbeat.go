package websocket

import (
	"log"
	"time"
)

// HeartbeatManager manages heartbeat/ping-pong mechanism
type HeartbeatManager struct {
	client   *Client
	interval time.Duration
	timeout  time.Duration
	stopChan chan struct{}
}

// NewHeartbeatManager creates a new heartbeat manager
func NewHeartbeatManager(client *Client) *HeartbeatManager {
	return &HeartbeatManager{
		client:   client,
		interval: 30 * time.Second,
		timeout:  10 * time.Second,
		stopChan: make(chan struct{}),
	}
}

// Start begins sending heartbeats
func (h *HeartbeatManager) Start() {
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()

	for {
		select {
		case <-h.stopChan:
			return
		case <-ticker.C:
			if !h.client.IsConnected() {
				return
			}

			if err := h.sendHeartbeat(); err != nil {
				log.Printf("⚠️  Heartbeat failed: %v", err)
				return
			}
		}
	}
}

// Stop stops sending heartbeats
func (h *HeartbeatManager) Stop() {
	close(h.stopChan)
}

// sendHeartbeat sends a heartbeat message to server
func (h *HeartbeatManager) sendHeartbeat() error {
	return h.client.Send("heartbeat", map[string]interface{}{
		"timestamp": time.Now().Unix(),
	})
}

// SetInterval sets heartbeat interval
func (h *HeartbeatManager) SetInterval(interval time.Duration) {
	h.interval = interval
}

// SetTimeout sets heartbeat timeout
func (h *HeartbeatManager) SetTimeout(timeout time.Duration) {
	h.timeout = timeout
}

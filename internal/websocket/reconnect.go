package websocket

import (
	"log"
	"math"
	"time"
)

// ReconnectManager handles automatic reconnection
type ReconnectManager struct {
	client         *Client
	maxAttempts    int
	baseDelay      time.Duration
	maxDelay       time.Duration
	currentAttempt int
	isReconnecting bool
	stopChan       chan struct{}
}

// NewReconnectManager creates a new reconnect manager
func NewReconnectManager(client *Client) *ReconnectManager {
	return &ReconnectManager{
		client:      client,
		maxAttempts: 10,
		baseDelay:   2 * time.Second,
		maxDelay:    5 * time.Minute,
		stopChan:    make(chan struct{}),
	}
}

// Start begins reconnection attempts
func (r *ReconnectManager) Start() {
	if r.isReconnecting {
		return
	}

	r.isReconnecting = true
	r.currentAttempt = 0

	go r.reconnectLoop()
}

// Stop stops reconnection attempts
func (r *ReconnectManager) Stop() {
	if !r.isReconnecting {
		return
	}

	close(r.stopChan)
	r.isReconnecting = false
}

// reconnectLoop attempts to reconnect with exponential backoff
func (r *ReconnectManager) reconnectLoop() {
	defer func() {
		r.isReconnecting = false
	}()

	for {
		select {
		case <-r.stopChan:
			log.Println("🛑 Reconnection stopped")
			return
		default:
			if r.currentAttempt >= r.maxAttempts {
				log.Printf("❌ Max reconnection attempts (%d) reached. Giving up.", r.maxAttempts)
				return
			}

			r.currentAttempt++
			delay := r.calculateDelay()

			log.Printf("🔄 Reconnection attempt %d/%d in %v...", r.currentAttempt, r.maxAttempts, delay)
			time.Sleep(delay)

			if err := r.client.Connect(); err != nil {
				log.Printf("❌ Reconnection attempt %d failed: %v", r.currentAttempt, err)
				continue
			}

			// Successfully reconnected
			log.Printf("✅ Successfully reconnected after %d attempts", r.currentAttempt)
			r.currentAttempt = 0
			r.isReconnecting = false
			return
		}
	}
}

// calculateDelay calculates exponential backoff delay
func (r *ReconnectManager) calculateDelay() time.Duration {
	// Exponential backoff: baseDelay * 2^attempt
	delay := float64(r.baseDelay) * math.Pow(2, float64(r.currentAttempt-1))

	if time.Duration(delay) > r.maxDelay {
		return r.maxDelay
	}

	return time.Duration(delay)
}

// SetMaxAttempts sets maximum reconnection attempts
func (r *ReconnectManager) SetMaxAttempts(attempts int) {
	r.maxAttempts = attempts
}

// SetBaseDelay sets base delay for reconnection
func (r *ReconnectManager) SetBaseDelay(delay time.Duration) {
	r.baseDelay = delay
}

// SetMaxDelay sets maximum delay between reconnection attempts
func (r *ReconnectManager) SetMaxDelay(delay time.Duration) {
	r.maxDelay = delay
}

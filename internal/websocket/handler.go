package websocket

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/Omelya/crypto_opportunity_client/internal/models"
)

// Handler manages WebSocket message handlers
type Handler struct {
	client            *Client
	onArbitrage       func(*models.ArbitrageOpportunity) error
	onTradeStatus     func(map[string]interface{}) error
	onServerCommand   func(map[string]interface{}) error
	onNotification    func(map[string]interface{}) error
}

// NewHandler creates a new message handler
func NewHandler(client *Client) *Handler {
	h := &Handler{
		client: client,
	}

	// Register default handlers
	client.OnMessage("arbitrage_opportunity", h.HandleArbitrageOpportunity)
	client.OnMessage("trade_status", h.HandleTradeStatus)
	client.OnMessage("command", h.HandleServerCommand)
	client.OnMessage("notification", h.HandleNotification)
	client.OnMessage("heartbeat_ack", h.HandleHeartbeatAck)

	return h
}

// OnArbitrage registers callback for arbitrage opportunities
func (h *Handler) OnArbitrage(callback func(*models.ArbitrageOpportunity) error) {
	h.onArbitrage = callback
}

// OnTradeStatus registers callback for trade status updates
func (h *Handler) OnTradeStatus(callback func(map[string]interface{}) error) {
	h.onTradeStatus = callback
}

// OnServerCommand registers callback for server commands
func (h *Handler) OnServerCommand(callback func(map[string]interface{}) error) {
	h.onServerCommand = callback
}

// OnNotification registers callback for notifications
func (h *Handler) OnNotification(callback func(map[string]interface{}) error) {
	h.onNotification = callback
}

// HandleArbitrageOpportunity handles incoming arbitrage opportunities
func (h *Handler) HandleArbitrageOpportunity(data json.RawMessage) error {
	var opp models.ArbitrageOpportunity
	if err := json.Unmarshal(data, &opp); err != nil {
		return fmt.Errorf("failed to parse arbitrage opportunity: %w", err)
	}

	log.Printf("📊 Arbitrage: %s | %s(%.2f) -> %s(%.2f) | Profit: %.2f%%",
		opp.Pair,
		opp.ExchangeBuy, opp.PriceBuy,
		opp.ExchangeSell, opp.PriceSell,
		opp.NetProfitPercent)

	if h.onArbitrage != nil {
		return h.onArbitrage(&opp)
	}

	return nil
}

// HandleTradeStatus handles trade status updates
func (h *Handler) HandleTradeStatus(data json.RawMessage) error {
	var status map[string]interface{}
	if err := json.Unmarshal(data, &status); err != nil {
		return fmt.Errorf("failed to parse trade status: %w", err)
	}

	log.Printf("📈 Trade Status: %v", status)

	if h.onTradeStatus != nil {
		return h.onTradeStatus(status)
	}

	return nil
}

// HandleServerCommand handles commands from server
func (h *Handler) HandleServerCommand(data json.RawMessage) error {
	var cmd map[string]interface{}
	if err := json.Unmarshal(data, &cmd); err != nil {
		return fmt.Errorf("failed to parse server command: %w", err)
	}

	action, ok := cmd["action"].(string)
	if !ok {
		return fmt.Errorf("invalid command format")
	}

	log.Printf("🎮 Server Command: %s", action)

	if h.onServerCommand != nil {
		return h.onServerCommand(cmd)
	}

	return nil
}

// HandleNotification handles notifications from server
func (h *Handler) HandleNotification(data json.RawMessage) error {
	var notification map[string]interface{}
	if err := json.Unmarshal(data, &notification); err != nil {
		return fmt.Errorf("failed to parse notification: %w", err)
	}

	log.Printf("🔔 Notification: %v", notification)

	if h.onNotification != nil {
		return h.onNotification(notification)
	}

	return nil
}

// HandleHeartbeatAck handles heartbeat acknowledgment
func (h *Handler) HandleHeartbeatAck(data json.RawMessage) error {
	// Silent heartbeat ack
	return nil
}

// SendTradeResult sends trade execution result to server
func (h *Handler) SendTradeResult(result *models.TradeResult) error {
	return h.client.Send("trade_executed", result)
}

// SendTradeUpdate sends trade update to server
func (h *Handler) SendTradeUpdate(opportunityID uint, status string, data map[string]interface{}) error {
	payload := map[string]interface{}{
		"opportunity_id": opportunityID,
		"status":         status,
		"data":           data,
	}
	return h.client.Send("trade_update", payload)
}

// SendError sends error report to server
func (h *Handler) SendError(opportunityID uint, errorMsg string) error {
	payload := map[string]interface{}{
		"opportunity_id": opportunityID,
		"error":          errorMsg,
	}
	return h.client.Send("trade_error", payload)
}

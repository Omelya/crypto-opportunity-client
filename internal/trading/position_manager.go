package trading

import (
	"fmt"
	"sync"

	"github.com/Omelya/crypto_opportunity_client/internal/models"
)

// PositionManager manages open trading positions
type PositionManager struct {
	positions map[uint]*models.Position
	mu        sync.RWMutex
}

// NewPositionManager creates a new position manager
func NewPositionManager() *PositionManager {
	return &PositionManager{
		positions: make(map[uint]*models.Position),
	}
}

// AddPosition adds a new position
func (pm *PositionManager) AddPosition(opp *models.ArbitrageOpportunity, amount float64) *models.Position {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	position := &models.Position{
		ID:           fmt.Sprintf("%d", opp.ID),
		Pair:         opp.Pair,
		BuyExchange:  opp.ExchangeBuy,
		SellExchange: opp.ExchangeSell,
		Amount:       amount,
		BuyPrice:     opp.PriceBuy,
		SellPrice:    opp.PriceSell,
		Status:       "pending",
		CreatedAt:    opp.ExpiresAt,
	}

	pm.positions[opp.ID] = position
	return position
}

// GetPosition retrieves a position by opportunity ID
func (pm *PositionManager) GetPosition(oppID uint) *models.Position {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.positions[oppID]
}

// UpdateStatus updates position status
func (pm *PositionManager) UpdateStatus(oppID uint, status string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if position, exists := pm.positions[oppID]; exists {
		position.Status = status
	}
}

// RemovePosition removes a completed or failed position
func (pm *PositionManager) RemovePosition(oppID uint) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	delete(pm.positions, oppID)
}

// GetOpenPositions returns all open positions
func (pm *PositionManager) GetOpenPositions() []*models.Position {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	positions := make([]*models.Position, 0, len(pm.positions))
	for _, pos := range pm.positions {
		if pos.Status != "completed" && pos.Status != "failed" {
			positions = append(positions, pos)
		}
	}

	return positions
}

// GetAllPositions returns all positions
func (pm *PositionManager) GetAllPositions() []*models.Position {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	positions := make([]*models.Position, 0, len(pm.positions))
	for _, pos := range pm.positions {
		positions = append(positions, pos)
	}

	return positions
}

// GetPositionCount returns total number of positions
func (pm *PositionManager) GetPositionCount() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return len(pm.positions)
}

// ClearCompleted clears all completed and failed positions
func (pm *PositionManager) ClearCompleted() int {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	cleared := 0
	for id, pos := range pm.positions {
		if pos.Status == "completed" || pos.Status == "failed" {
			delete(pm.positions, id)
			cleared++
		}
	}

	return cleared
}

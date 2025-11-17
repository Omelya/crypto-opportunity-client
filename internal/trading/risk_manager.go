package trading

import (
	"fmt"
	"sync"
	"time"

	"github.com/Omelya/crypto_opportunity_client/internal/models"
)

// RiskManager manages trading risk
type RiskManager struct {
	maxPositionSize  float64
	maxDailyTrades   int
	maxDailyLoss     float64
	minProfitPercent float64
	maxSlippage      float64

	currentDailyTrades int
	currentDailyLoss   float64
	openPositions      int
	lastResetDate      time.Time

	mu sync.RWMutex
}

// NewRiskManager creates a new risk manager
func NewRiskManager(
	maxPositionSize float64,
	maxDailyTrades int,
	maxDailyLoss float64,
	minProfitPercent float64,
	maxSlippage float64,
) *RiskManager {
	return &RiskManager{
		maxPositionSize:  maxPositionSize,
		maxDailyTrades:   maxDailyTrades,
		maxDailyLoss:     maxDailyLoss,
		minProfitPercent: minProfitPercent,
		maxSlippage:      maxSlippage,
		lastResetDate:    time.Now(),
	}
}

// CanTrade checks if a trade can be executed based on risk parameters
func (rm *RiskManager) CanTrade(opp *models.ArbitrageOpportunity) (bool, string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	// Reset daily counters if it's a new day
	rm.resetIfNewDay()

	// Check if profit meets minimum requirement
	if opp.NetProfitPercent < rm.minProfitPercent {
		return false, fmt.Sprintf("profit %.2f%% below minimum %.2f%%",
			opp.NetProfitPercent, rm.minProfitPercent)
	}

	// Check daily trade limit
	if rm.currentDailyTrades >= rm.maxDailyTrades {
		return false, fmt.Sprintf("daily trade limit reached (%d/%d)",
			rm.currentDailyTrades, rm.maxDailyTrades)
	}

	// Check daily loss limit
	if rm.currentDailyLoss >= rm.maxDailyLoss {
		return false, fmt.Sprintf("daily loss limit reached ($%.2f/$%.2f)",
			rm.currentDailyLoss, rm.maxDailyLoss)
	}

	// Check position size
	if opp.RecommendedAmount > rm.maxPositionSize {
		return false, fmt.Sprintf("position size $%.2f exceeds maximum $%.2f",
			opp.RecommendedAmount, rm.maxPositionSize)
	}

	// Check if opportunity is still valid (not expired)
	if time.Now().After(opp.ExpiresAt) {
		return false, "opportunity expired"
	}

	return true, ""
}

// CalculatePositionSize calculates optimal position size
func (rm *RiskManager) CalculatePositionSize(opp *models.ArbitrageOpportunity) float64 {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	// Start with recommended amount
	size := opp.RecommendedAmount

	// Cap at max position size
	if size > rm.maxPositionSize {
		size = rm.maxPositionSize
	}

	// Reduce size based on current daily loss
	if rm.currentDailyLoss > 0 {
		lossRatio := rm.currentDailyLoss / rm.maxDailyLoss
		if lossRatio > 0.5 {
			// If we've lost more than 50% of daily limit, reduce position size
			size = size * (1 - lossRatio*0.5)
		}
	}

	return size
}

// RecordTrade records a trade for risk tracking
func (rm *RiskManager) RecordTrade(profit float64) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.currentDailyTrades++

	if profit < 0 {
		rm.currentDailyLoss += -profit
	}
}

// IncrementOpenPositions increments open positions counter
func (rm *RiskManager) IncrementOpenPositions() {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.openPositions++
}

// DecrementOpenPositions decrements open positions counter
func (rm *RiskManager) DecrementOpenPositions() {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if rm.openPositions > 0 {
		rm.openPositions--
	}
}

// GetOpenPositions returns current open positions count
func (rm *RiskManager) GetOpenPositions() int {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.openPositions
}

// GetDailyStats returns daily statistics
func (rm *RiskManager) GetDailyStats() map[string]interface{} {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	return map[string]interface{}{
		"daily_trades":         rm.currentDailyTrades,
		"max_daily_trades":     rm.maxDailyTrades,
		"daily_loss":           rm.currentDailyLoss,
		"max_daily_loss":       rm.maxDailyLoss,
		"open_positions":       rm.openPositions,
		"max_position_size":    rm.maxPositionSize,
		"min_profit_percent":   rm.minProfitPercent,
	}
}

// ResetDaily resets daily counters manually
func (rm *RiskManager) ResetDaily() {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.currentDailyTrades = 0
	rm.currentDailyLoss = 0
	rm.lastResetDate = time.Now()
}

// resetIfNewDay resets counters if it's a new day
func (rm *RiskManager) resetIfNewDay() {
	now := time.Now()
	if !isSameDay(rm.lastResetDate, now) {
		rm.currentDailyTrades = 0
		rm.currentDailyLoss = 0
		rm.lastResetDate = now
	}
}

// isSameDay checks if two times are on the same day
func isSameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// UpdateSettings updates risk manager settings
func (rm *RiskManager) UpdateSettings(
	maxPositionSize float64,
	maxDailyTrades int,
	maxDailyLoss float64,
	minProfitPercent float64,
	maxSlippage float64,
) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if maxPositionSize > 0 {
		rm.maxPositionSize = maxPositionSize
	}
	if maxDailyTrades > 0 {
		rm.maxDailyTrades = maxDailyTrades
	}
	if maxDailyLoss > 0 {
		rm.maxDailyLoss = maxDailyLoss
	}
	if minProfitPercent >= 0 {
		rm.minProfitPercent = minProfitPercent
	}
	if maxSlippage >= 0 {
		rm.maxSlippage = maxSlippage
	}
}

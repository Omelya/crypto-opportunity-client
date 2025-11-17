package trading

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Omelya/crypto_opportunity_client/internal/config"
	"github.com/Omelya/crypto_opportunity_client/internal/exchange"
	"github.com/Omelya/crypto_opportunity_client/internal/models"
)

// Bot represents the main trading bot
type Bot struct {
	config       *config.Config
	exchanges    *exchange.Factory
	riskManager  *RiskManager
	positionMgr  *PositionManager
	executor     *Executor
	isActive     bool
	autoExecute  bool
	mu           sync.RWMutex

	// Statistics
	totalTrades      int
	successfulTrades int
	failedTrades     int
	totalProfit      float64

	// Callbacks
	onTradeComplete func(*models.TradeResult)
	onTradeError    func(error)
}

// NewBot creates a new trading bot
func NewBot(cfg *config.Config, exchanges *exchange.Factory) *Bot {
	riskManager := NewRiskManager(
		cfg.Trading.MaxPositionSize,
		cfg.Trading.MaxDailyTrades,
		cfg.Trading.MaxDailyLoss,
		cfg.Trading.MinProfitPercent,
		cfg.Risk.MaxSlippage,
	)

	positionMgr := NewPositionManager()

	executor := NewExecutor(
		exchanges,
		time.Duration(cfg.Risk.OrderTimeout)*time.Second,
	)

	return &Bot{
		config:      cfg,
		exchanges:   exchanges,
		riskManager: riskManager,
		positionMgr: positionMgr,
		executor:    executor,
		isActive:    false,
		autoExecute: cfg.Trading.AutoExecute,
	}
}

// Start starts the trading bot
func (b *Bot) Start() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.isActive {
		return fmt.Errorf("bot is already running")
	}

	if !b.config.Trading.Enabled {
		return fmt.Errorf("trading is disabled in configuration")
	}

	b.isActive = true
	log.Println("🤖 Trading bot started")
	log.Printf("   Auto-execute: %v", b.autoExecute)
	log.Printf("   Max position size: $%.2f", b.config.Trading.MaxPositionSize)
	log.Printf("   Min profit: %.2f%%", b.config.Trading.MinProfitPercent)

	return nil
}

// Stop stops the trading bot
func (b *Bot) Stop() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.isActive {
		return fmt.Errorf("bot is not running")
	}

	b.isActive = false
	log.Println("🛑 Trading bot stopped")

	return nil
}

// IsActive returns whether bot is active
func (b *Bot) IsActive() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.isActive
}

// ProcessOpportunity processes an arbitrage opportunity
func (b *Bot) ProcessOpportunity(opp *models.ArbitrageOpportunity) error {
	if !b.IsActive() {
		return fmt.Errorf("bot is not active")
	}

	log.Printf("📊 Processing opportunity #%d: %s", opp.ID, opp.Pair)

	// Check if we can trade
	canTrade, reason := b.riskManager.CanTrade(opp)
	if !canTrade {
		log.Printf("⚠️  Trade rejected: %s", reason)
		return fmt.Errorf("trade rejected: %s", reason)
	}

	// Calculate position size
	positionSize := b.riskManager.CalculatePositionSize(opp)
	log.Printf("💼 Position size: $%.2f", positionSize)

	// If auto-execute is disabled, just log and return
	if !b.autoExecute {
		log.Printf("⏸️  Auto-execute disabled. Trade opportunity logged but not executed.")
		return nil
	}

	// Execute trade asynchronously
	go b.executeTrade(opp, positionSize)

	return nil
}

// executeTrade executes a trade
func (b *Bot) executeTrade(opp *models.ArbitrageOpportunity, amount float64) {
	// Add position
	position := b.positionMgr.AddPosition(opp, amount)
	b.riskManager.IncrementOpenPositions()

	defer func() {
		b.riskManager.DecrementOpenPositions()
		b.positionMgr.RemovePosition(opp.ID)
	}()

	// Execute arbitrage
	result, err := b.executor.ExecuteArbitrage(opp, amount)

	// Update statistics
	b.mu.Lock()
	b.totalTrades++
	if err == nil && result.Success {
		b.successfulTrades++
		b.totalProfit += result.ActualProfit
		b.riskManager.RecordTrade(result.ActualProfit)
		position.Status = "completed"
	} else {
		b.failedTrades++
		position.Status = "failed"
		if result != nil && result.ActualProfit < 0 {
			b.riskManager.RecordTrade(result.ActualProfit)
		}
	}
	b.mu.Unlock()

	// Call callbacks
	if err != nil {
		log.Printf("❌ Trade #%d failed: %v", opp.ID, err)
		if b.onTradeError != nil {
			b.onTradeError(err)
		}
	} else if result.Success {
		log.Printf("✅ Trade #%d completed successfully", opp.ID)
		if b.onTradeComplete != nil {
			b.onTradeComplete(result)
		}
	}
}

// GetStats returns bot statistics
func (b *Bot) GetStats() *models.Statistics {
	b.mu.RLock()
	defer b.mu.RUnlock()

	winRate := 0.0
	if b.totalTrades > 0 {
		winRate = (float64(b.successfulTrades) / float64(b.totalTrades)) * 100
	}

	avgProfit := 0.0
	if b.successfulTrades > 0 {
		avgProfit = b.totalProfit / float64(b.successfulTrades)
	}

	return &models.Statistics{
		TotalTrades:      b.totalTrades,
		SuccessfulTrades: b.successfulTrades,
		FailedTrades:     b.failedTrades,
		NetProfit:        b.totalProfit,
		WinRate:          winRate,
		AvgProfit:        avgProfit,
		Period:           "session",
	}
}

// GetRiskStats returns risk management statistics
func (b *Bot) GetRiskStats() map[string]interface{} {
	return b.riskManager.GetDailyStats()
}

// GetOpenPositions returns open positions
func (b *Bot) GetOpenPositions() []*models.Position {
	return b.positionMgr.GetOpenPositions()
}

// SetAutoExecute enables or disables auto-execution
func (b *Bot) SetAutoExecute(enabled bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.autoExecute = enabled
	log.Printf("🎛️  Auto-execute: %v", enabled)
}

// OnTradeComplete sets callback for trade completion
func (b *Bot) OnTradeComplete(callback func(*models.TradeResult)) {
	b.onTradeComplete = callback
}

// OnTradeError sets callback for trade errors
func (b *Bot) OnTradeError(callback func(error)) {
	b.onTradeError = callback
}

// UpdateConfig updates bot configuration
func (b *Bot) UpdateConfig(cfg *config.Config) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.config = cfg
	b.autoExecute = cfg.Trading.AutoExecute

	// Update risk manager
	b.riskManager.UpdateSettings(
		cfg.Trading.MaxPositionSize,
		cfg.Trading.MaxDailyTrades,
		cfg.Trading.MaxDailyLoss,
		cfg.Trading.MinProfitPercent,
		cfg.Risk.MaxSlippage,
	)

	log.Println("⚙️  Bot configuration updated")
}

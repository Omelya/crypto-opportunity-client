package models

import "time"

// ArbitrageOpportunity represents an arbitrage opportunity from the server
type ArbitrageOpportunity struct {
	ID                  uint      `json:"id"`
	Pair                string    `json:"pair"`
	BaseAsset           string    `json:"base_asset"`   // e.g., "BTC"
	QuoteAsset          string    `json:"quote_asset"`  // e.g., "USDT"
	ExchangeBuy         string    `json:"exchange_buy"`
	ExchangeSell        string    `json:"exchange_sell"`
	PriceBuy            float64   `json:"price_buy"`
	PriceSell           float64   `json:"price_sell"`
	NetProfitPercent    float64   `json:"net_profit_percent"`
	RecommendedAmount   float64   `json:"recommended_amount"`
	ExpiresAt           time.Time `json:"expires_at"`
	TradingFeePercent   float64   `json:"trading_fee_percent,omitempty"`
	WithdrawalFeeUSD    float64   `json:"withdrawal_fee_usd,omitempty"`
}

// Trade represents a completed or in-progress trade
type Trade struct {
	ID                  uint       `json:"id" gorm:"primaryKey"`
	OpportunityID       uint       `json:"opportunity_id"`
	Pair                string     `json:"pair" gorm:"index"`
	BuyExchange         string     `json:"buy_exchange"`
	SellExchange        string     `json:"sell_exchange"`
	Amount              float64    `json:"amount"`
	BuyPrice            float64    `json:"buy_price"`
	SellPrice           float64    `json:"sell_price"`
	BuyOrderID          string     `json:"buy_order_id"`
	SellOrderID         string     `json:"sell_order_id"`
	ExpectedProfit      float64    `json:"expected_profit"`
	ActualProfit        float64    `json:"actual_profit"`
	ActualProfitPercent float64    `json:"actual_profit_percent"`
	Status              string     `json:"status" gorm:"index"` // pending, executing, completed, failed, stuck
	IsStuck             bool       `json:"is_stuck" gorm:"index"` // Buy filled but sell failed
	Error               string     `json:"error,omitempty"`
	ExecutionTimeMs     int        `json:"execution_time_ms"`
	CreatedAt           time.Time  `json:"created_at"`
	CompletedAt         *time.Time `json:"completed_at,omitempty"`
}

// Position represents an open trading position
type Position struct {
	ID           string    `json:"id"`
	Pair         string    `json:"pair"`
	BuyExchange  string    `json:"buy_exchange"`
	SellExchange string    `json:"sell_exchange"`
	Amount       float64   `json:"amount"`
	BuyPrice     float64   `json:"buy_price"`
	SellPrice    float64   `json:"sell_price"`
	Status       string    `json:"status"` // pending, partial, completed, failed
	CreatedAt    time.Time `json:"created_at"`
}

// Statistics represents trading statistics
type Statistics struct {
	TotalTrades      int       `json:"total_trades"`
	SuccessfulTrades int       `json:"successful_trades"`
	FailedTrades     int       `json:"failed_trades"`
	TotalProfit      float64   `json:"total_profit"`
	TotalLoss        float64   `json:"total_loss"`
	NetProfit        float64   `json:"net_profit"`
	BestTrade        float64   `json:"best_trade"`
	WorstTrade       float64   `json:"worst_trade"`
	AvgProfit        float64   `json:"avg_profit"`
	WinRate          float64   `json:"win_rate"` // Percentage
	TotalVolume      float64   `json:"total_volume"`
	LastTradeAt      *time.Time `json:"last_trade_at,omitempty"`
	Period           string    `json:"period,omitempty"` // today, week, month, all
}

// WSMessage represents a WebSocket message
type WSMessage struct {
	Type      string                 `json:"type"`
	Data      interface{}            `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// AuthResponse represents authentication response from server
type AuthResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
	UserID       uint      `json:"user_id"`
}

// TradeResult represents the result of a trade execution
type TradeResult struct {
	Success             bool       `json:"success"`
	OpportunityID       uint       `json:"opportunity_id"`
	BuyOrderID          string     `json:"buy_order_id,omitempty"`
	SellOrderID         string     `json:"sell_order_id,omitempty"`
	ActualProfit        float64    `json:"actual_profit"`
	ActualProfitPercent float64    `json:"actual_profit_percent"`
	ExecutionTimeMs     int        `json:"execution_time_ms"`
	Error               string     `json:"error,omitempty"`
	CompletedAt         time.Time  `json:"completed_at"`
}

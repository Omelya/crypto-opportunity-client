package storage

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/Omelya/crypto_opportunity_client/internal/models"
)

// TradeHistory manages trade history storage
type TradeHistory struct {
	db *gorm.DB
}

// NewTradeHistory creates a new trade history manager
func NewTradeHistory(db *gorm.DB) *TradeHistory {
	return &TradeHistory{db: db}
}

// Save saves a trade to database
func (th *TradeHistory) Save(trade *models.Trade) error {
	return th.db.Create(trade).Error
}

// Update updates a trade in database
func (th *TradeHistory) Update(trade *models.Trade) error {
	return th.db.Save(trade).Error
}

// GetByID retrieves a trade by ID
func (th *TradeHistory) GetByID(id uint) (*models.Trade, error) {
	var trade models.Trade
	err := th.db.First(&trade, id).Error
	if err != nil {
		return nil, err
	}
	return &trade, nil
}

// GetByOpportunityID retrieves trade by opportunity ID
func (th *TradeHistory) GetByOpportunityID(oppID uint) (*models.Trade, error) {
	var trade models.Trade
	err := th.db.Where("opportunity_id = ?", oppID).First(&trade).Error
	if err != nil {
		return nil, err
	}
	return &trade, nil
}

// GetAll retrieves all trades with optional filters
func (th *TradeHistory) GetAll(limit, offset int) ([]*models.Trade, error) {
	var trades []*models.Trade
	err := th.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&trades).Error
	return trades, err
}

// GetByStatus retrieves trades by status
func (th *TradeHistory) GetByStatus(status string, limit int) ([]*models.Trade, error) {
	var trades []*models.Trade
	err := th.db.Where("status = ?", status).Order("created_at DESC").Limit(limit).Find(&trades).Error
	return trades, err
}

// GetByPair retrieves trades by trading pair
func (th *TradeHistory) GetByPair(pair string, limit int) ([]*models.Trade, error) {
	var trades []*models.Trade
	err := th.db.Where("pair = ?", pair).Order("created_at DESC").Limit(limit).Find(&trades).Error
	return trades, err
}

// GetByDateRange retrieves trades within date range
func (th *TradeHistory) GetByDateRange(start, end time.Time, limit int) ([]*models.Trade, error) {
	var trades []*models.Trade
	err := th.db.Where("created_at BETWEEN ? AND ?", start, end).
		Order("created_at DESC").
		Limit(limit).
		Find(&trades).Error
	return trades, err
}

// GetToday retrieves today's trades
func (th *TradeHistory) GetToday() ([]*models.Trade, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return th.GetByDateRange(startOfDay, now, 1000)
}

// GetThisWeek retrieves this week's trades
func (th *TradeHistory) GetThisWeek() ([]*models.Trade, error) {
	now := time.Now()
	startOfWeek := now.AddDate(0, 0, -int(now.Weekday()))
	startOfWeek = time.Date(startOfWeek.Year(), startOfWeek.Month(), startOfWeek.Day(), 0, 0, 0, 0, startOfWeek.Location())
	return th.GetByDateRange(startOfWeek, now, 1000)
}

// GetThisMonth retrieves this month's trades
func (th *TradeHistory) GetThisMonth() ([]*models.Trade, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	return th.GetByDateRange(startOfMonth, now, 1000)
}

// DeleteOlderThan deletes trades older than specified days
func (th *TradeHistory) DeleteOlderThan(days int) (int64, error) {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	result := th.db.Where("created_at < ?", cutoffDate).Delete(&models.Trade{})
	return result.RowsAffected, result.Error
}

// Count returns total number of trades
func (th *TradeHistory) Count() (int64, error) {
	var count int64
	err := th.db.Model(&models.Trade{}).Count(&count).Error
	return count, err
}

// CountByStatus returns count of trades by status
func (th *TradeHistory) CountByStatus(status string) (int64, error) {
	var count int64
	err := th.db.Model(&models.Trade{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

// SaveTradeResult saves a trade result
func (th *TradeHistory) SaveTradeResult(result *models.TradeResult) error {
	trade := &models.Trade{
		OpportunityID:       result.OpportunityID,
		BuyOrderID:          result.BuyOrderID,
		SellOrderID:         result.SellOrderID,
		ActualProfit:        result.ActualProfit,
		ActualProfitPercent: result.ActualProfitPercent,
		ExecutionTimeMs:     result.ExecutionTimeMs,
		CreatedAt:           result.CompletedAt,
	}

	if result.Success {
		trade.Status = "completed"
		trade.CompletedAt = &result.CompletedAt
	} else {
		trade.Status = "failed"
		trade.Error = result.Error
	}

	return th.Save(trade)
}

// GetLatest retrieves the most recent N trades
func (th *TradeHistory) GetLatest(n int) ([]*models.Trade, error) {
	return th.GetAll(n, 0)
}

// GetSuccessful retrieves successful trades
func (th *TradeHistory) GetSuccessful(limit int) ([]*models.Trade, error) {
	return th.GetByStatus("completed", limit)
}

// GetFailed retrieves failed trades
func (th *TradeHistory) GetFailed(limit int) ([]*models.Trade, error) {
	return th.GetByStatus("failed", limit)
}

// Clear deletes all trades (use with caution!)
func (th *TradeHistory) Clear() error {
	return th.db.Where("1 = 1").Delete(&models.Trade{}).Error
}

// Export exports trades to JSON format
func (th *TradeHistory) Export(start, end time.Time) ([]*models.Trade, error) {
	return th.GetByDateRange(start, end, 10000)
}

// GetBestTrade returns the most profitable trade
func (th *TradeHistory) GetBestTrade() (*models.Trade, error) {
	var trade models.Trade
	err := th.db.Where("status = ?", "completed").
		Order("actual_profit DESC").
		First(&trade).Error
	if err != nil {
		return nil, err
	}
	return &trade, nil
}

// GetWorstTrade returns the least profitable trade
func (th *TradeHistory) GetWorstTrade() (*models.Trade, error) {
	var trade models.Trade
	err := th.db.Where("status = ?", "completed").
		Order("actual_profit ASC").
		First(&trade).Error
	if err != nil {
		return nil, err
	}
	return &trade, nil
}

// GetAverageProfit calculates average profit
func (th *TradeHistory) GetAverageProfit() (float64, error) {
	var avgProfit float64
	err := th.db.Model(&models.Trade{}).
		Where("status = ?", "completed").
		Select("COALESCE(AVG(actual_profit), 0)").
		Scan(&avgProfit).Error
	return avgProfit, err
}

// GetTotalProfit calculates total profit
func (th *TradeHistory) GetTotalProfit() (float64, error) {
	var totalProfit float64
	err := th.db.Model(&models.Trade{}).
		Where("status = ?", "completed").
		Select("COALESCE(SUM(actual_profit), 0)").
		Scan(&totalProfit).Error
	return totalProfit, err
}

// GetWinRate calculates win rate percentage
func (th *TradeHistory) GetWinRate() (float64, error) {
	totalCount, err := th.Count()
	if err != nil || totalCount == 0 {
		return 0, err
	}

	successCount, err := th.CountByStatus("completed")
	if err != nil {
		return 0, err
	}

	return (float64(successCount) / float64(totalCount)) * 100, nil
}

// Cleanup removes old trades based on retention days
func (th *TradeHistory) Cleanup(retentionDays int) error {
	deleted, err := th.DeleteOlderThan(retentionDays)
	if err != nil {
		return err
	}

	if deleted > 0 {
		fmt.Printf("🗑️  Cleaned up %d old trades\n", deleted)
	}

	return nil
}

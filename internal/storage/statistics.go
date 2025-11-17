package storage

import (
	"time"

	"github.com/Omelya/crypto_opportunity_client/internal/models"
	"gorm.io/gorm"
)

// Statistics manages trading statistics
type Statistics struct {
	db           *gorm.DB
	tradeHistory *TradeHistory
}

// NewStatistics creates a new statistics manager
func NewStatistics(db *gorm.DB) *Statistics {
	return &Statistics{
		db:           db,
		tradeHistory: NewTradeHistory(db),
	}
}

// GetOverall returns overall statistics for all trades
func (s *Statistics) GetOverall() (*models.Statistics, error) {
	totalCount, _ := s.tradeHistory.Count()
	successCount, _ := s.tradeHistory.CountByStatus("completed")
	failedCount, _ := s.tradeHistory.CountByStatus("failed")
	totalProfit, _ := s.tradeHistory.GetTotalProfit()
	avgProfit, _ := s.tradeHistory.GetAverageProfit()
	winRate, _ := s.tradeHistory.GetWinRate()

	bestTrade, _ := s.tradeHistory.GetBestTrade()
	worstTrade, _ := s.tradeHistory.GetWorstTrade()

	var bestTradeProfit float64
	var worstTradeProfit float64
	var lastTradeAt *time.Time

	if bestTrade != nil {
		bestTradeProfit = bestTrade.ActualProfit
	}
	if worstTrade != nil {
		worstTradeProfit = worstTrade.ActualProfit
	}

	// Get last trade time
	latestTrades, err := s.tradeHistory.GetLatest(1)
	if err == nil && len(latestTrades) > 0 {
		lastTradeAt = &latestTrades[0].CreatedAt
	}

	totalLoss := 0.0
	if totalProfit < 0 {
		totalLoss = -totalProfit
		totalProfit = 0
	}

	return &models.Statistics{
		TotalTrades:      int(totalCount),
		SuccessfulTrades: int(successCount),
		FailedTrades:     int(failedCount),
		TotalProfit:      totalProfit,
		TotalLoss:        totalLoss,
		NetProfit:        totalProfit - totalLoss,
		BestTrade:        bestTradeProfit,
		WorstTrade:       worstTradeProfit,
		AvgProfit:        avgProfit,
		WinRate:          winRate,
		LastTradeAt:      lastTradeAt,
		Period:           "all",
	}, nil
}

// GetToday returns today's statistics
func (s *Statistics) GetToday() (*models.Statistics, error) {
	trades, err := s.tradeHistory.GetToday()
	if err != nil {
		return nil, err
	}

	return s.calculateStats(trades, "today"), nil
}

// GetThisWeek returns this week's statistics
func (s *Statistics) GetThisWeek() (*models.Statistics, error) {
	trades, err := s.tradeHistory.GetThisWeek()
	if err != nil {
		return nil, err
	}

	return s.calculateStats(trades, "week"), nil
}

// GetThisMonth returns this month's statistics
func (s *Statistics) GetThisMonth() (*models.Statistics, error) {
	trades, err := s.tradeHistory.GetThisMonth()
	if err != nil {
		return nil, err
	}

	return s.calculateStats(trades, "month"), nil
}

// GetByPeriod returns statistics for a specific period
func (s *Statistics) GetByPeriod(start, end time.Time) (*models.Statistics, error) {
	trades, err := s.tradeHistory.GetByDateRange(start, end, 10000)
	if err != nil {
		return nil, err
	}

	return s.calculateStats(trades, "custom"), nil
}

// calculateStats calculates statistics from a list of trades
func (s *Statistics) calculateStats(trades []*models.Trade, period string) *models.Statistics {
	stats := &models.Statistics{
		Period: period,
	}

	if len(trades) == 0 {
		return stats
	}

	var totalProfit float64
	var totalLoss float64
	var bestTrade float64
	var worstTrade float64
	var totalVolume float64
	var lastTradeAt *time.Time

	for _, trade := range trades {
		stats.TotalTrades++

		if trade.Status == "completed" {
			stats.SuccessfulTrades++
			if trade.ActualProfit > 0 {
				totalProfit += trade.ActualProfit
			} else {
				totalLoss += -trade.ActualProfit
			}

			// Calculate volume (buy amount + sell amount)
			volume := (trade.Amount * trade.BuyPrice) + (trade.Amount * trade.SellPrice)
			totalVolume += volume

			// Track best and worst trades
			if trade.ActualProfit > bestTrade {
				bestTrade = trade.ActualProfit
			}
			if worstTrade == 0 || trade.ActualProfit < worstTrade {
				worstTrade = trade.ActualProfit
			}

			// Track last trade time
			if lastTradeAt == nil || trade.CreatedAt.After(*lastTradeAt) {
				lastTradeAt = &trade.CreatedAt
			}
		} else if trade.Status == "failed" {
			stats.FailedTrades++
		}
	}

	stats.TotalProfit = totalProfit
	stats.TotalLoss = totalLoss
	stats.NetProfit = totalProfit - totalLoss
	stats.BestTrade = bestTrade
	stats.WorstTrade = worstTrade
	stats.TotalVolume = totalVolume
	stats.LastTradeAt = lastTradeAt

	// Calculate averages
	if stats.SuccessfulTrades > 0 {
		stats.AvgProfit = stats.NetProfit / float64(stats.SuccessfulTrades)
	}

	// Calculate win rate
	if stats.TotalTrades > 0 {
		stats.WinRate = (float64(stats.SuccessfulTrades) / float64(stats.TotalTrades)) * 100
	}

	return stats
}

// GetPairStatistics returns statistics grouped by trading pair
func (s *Statistics) GetPairStatistics() (map[string]*models.Statistics, error) {
	var trades []*models.Trade
	if err := s.db.Find(&trades).Error; err != nil {
		return nil, err
	}

	pairStats := make(map[string][]*models.Trade)
	for _, trade := range trades {
		pairStats[trade.Pair] = append(pairStats[trade.Pair], trade)
	}

	result := make(map[string]*models.Statistics)
	for pair, pairTrades := range pairStats {
		result[pair] = s.calculateStats(pairTrades, "pair")
	}

	return result, nil
}

// GetExchangeStatistics returns statistics grouped by exchange
func (s *Statistics) GetExchangeStatistics() (map[string]*models.Statistics, error) {
	var trades []*models.Trade
	if err := s.db.Find(&trades).Error; err != nil {
		return nil, err
	}

	buyExchangeStats := make(map[string][]*models.Trade)
	sellExchangeStats := make(map[string][]*models.Trade)

	for _, trade := range trades {
		buyExchangeStats[trade.BuyExchange] = append(buyExchangeStats[trade.BuyExchange], trade)
		sellExchangeStats[trade.SellExchange] = append(sellExchangeStats[trade.SellExchange], trade)
	}

	result := make(map[string]*models.Statistics)

	// Combine buy and sell stats
	for exchange, trades := range buyExchangeStats {
		result[exchange] = s.calculateStats(trades, "exchange")
	}

	return result, nil
}

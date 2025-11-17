package trading

import (
	"fmt"
	"log"
	"time"

	"github.com/Omelya/crypto_opportunity_client/internal/exchange"
	"github.com/Omelya/crypto_opportunity_client/internal/models"
)

// Executor executes arbitrage trades
type Executor struct {
	exchanges    *exchange.Factory
	orderTimeout time.Duration
}

// NewExecutor creates a new trade executor
func NewExecutor(exchanges *exchange.Factory, orderTimeout time.Duration) *Executor {
	return &Executor{
		exchanges:    exchanges,
		orderTimeout: orderTimeout,
	}
}

// ExecuteArbitrage executes an arbitrage opportunity
func (e *Executor) ExecuteArbitrage(opp *models.ArbitrageOpportunity, amount float64) (*models.TradeResult, error) {
	startTime := time.Now()

	log.Printf("🚀 Executing arbitrage: %s | Buy: %s @ %.8f | Sell: %s @ %.8f | Amount: $%.2f",
		opp.Pair, opp.ExchangeBuy, opp.PriceBuy, opp.ExchangeSell, opp.PriceSell, amount)

	// Get exchange clients
	buyClient, err := e.exchanges.GetClient(opp.ExchangeBuy)
	if err != nil {
		return e.createErrorResult(opp.ID, fmt.Sprintf("buy exchange not found: %v", err), startTime), err
	}

	sellClient, err := e.exchanges.GetClient(opp.ExchangeSell)
	if err != nil {
		return e.createErrorResult(opp.ID, fmt.Sprintf("sell exchange not found: %v", err), startTime), err
	}

	// Calculate quantity to trade
	quantity := amount / opp.PriceBuy

	// Step 1: Check balances
	if err := e.checkBalances(buyClient, sellClient, opp, amount, quantity); err != nil {
		return e.createErrorResult(opp.ID, fmt.Sprintf("balance check failed: %v", err), startTime), err
	}

	// Step 2: Place buy order
	log.Printf("📈 Placing BUY order on %s: %.8f %s", opp.ExchangeBuy, quantity, opp.Pair)
	buyOrder, err := e.placeBuyOrder(buyClient, opp, quantity)
	if err != nil {
		return e.createErrorResult(opp.ID, fmt.Sprintf("buy order failed: %v", err), startTime), err
	}

	log.Printf("✅ Buy order placed: %s", buyOrder.OrderID)

	// Step 3: Wait for buy order to fill
	buyOrder, err = e.waitForOrderFill(buyClient, opp.Pair, buyOrder.OrderID)
	if err != nil {
		// Try to cancel the order
		buyClient.CancelOrder(opp.Pair, buyOrder.OrderID)
		return e.createErrorResult(opp.ID, fmt.Sprintf("buy order not filled: %v", err), startTime), err
	}

	actualBuyPrice := buyOrder.Price
	actualQuantity := buyOrder.ExecutedQty

	log.Printf("✅ Buy order filled: %.8f @ %.8f", actualQuantity, actualBuyPrice)

	// Step 4: Place sell order
	log.Printf("📉 Placing SELL order on %s: %.8f %s", opp.ExchangeSell, actualQuantity, opp.Pair)
	sellOrder, err := e.placeSellOrder(sellClient, opp, actualQuantity)
	if err != nil {
		// CRITICAL: Buy filled but sell placement failed - stuck trade!
		log.Printf("🔴 STUCK TRADE: Buy filled on %s but sell placement failed on %s: %v",
			opp.ExchangeBuy, opp.ExchangeSell, err)
		return e.createStuckTradeResult(opp.ID, buyOrder, nil, "sell_placement_failed", err.Error(), startTime), err
	}

	log.Printf("✅ Sell order placed: %s", sellOrder.OrderID)

	// Step 5: Wait for sell order to fill
	sellOrder, err = e.waitForOrderFill(sellClient, opp.Pair, sellOrder.OrderID)
	if err != nil {
		// Try to cancel the order
		sellClient.CancelOrder(opp.Pair, sellOrder.OrderID)

		// CRITICAL: Buy filled but sell not filled - stuck trade!
		log.Printf("🔴 STUCK TRADE: Buy filled on %s but sell not filled on %s: %v",
			opp.ExchangeBuy, opp.ExchangeSell, err)
		return e.createStuckTradeResult(opp.ID, buyOrder, sellOrder, "sell_fill_failed", err.Error(), startTime), err
	}

	actualSellPrice := sellOrder.Price

	log.Printf("✅ Sell order filled: %.8f @ %.8f", sellOrder.ExecutedQty, actualSellPrice)

	// Step 6: Calculate actual profit
	buyValue := actualQuantity * actualBuyPrice
	sellValue := actualQuantity * actualSellPrice

	// Subtract trading fees
	buyFee := buyValue * (buyClient.GetTradingFee() / 100)
	sellFee := sellValue * (sellClient.GetTradingFee() / 100)

	actualProfit := sellValue - buyValue - buyFee - sellFee
	actualProfitPercent := (actualProfit / buyValue) * 100

	executionTime := time.Since(startTime)

	log.Printf("💰 Trade completed! Profit: $%.2f (%.2f%%) in %v",
		actualProfit, actualProfitPercent, executionTime)

	return &models.TradeResult{
		Success:             true,
		OpportunityID:       opp.ID,
		BuyOrderID:          buyOrder.OrderID,
		SellOrderID:         sellOrder.OrderID,
		ActualProfit:        actualProfit,
		ActualProfitPercent: actualProfitPercent,
		ExecutionTimeMs:     int(executionTime.Milliseconds()),
		CompletedAt:         time.Now(),
	}, nil
}

// checkBalances checks if exchanges have sufficient balance
func (e *Executor) checkBalances(buyClient, sellClient exchange.Client, opp *models.ArbitrageOpportunity, amount, quantity float64) error {
	// Extract base and quote assets - prefer from server, fallback to parsing
	baseAsset, quoteAsset := getAssets(opp)

	// Check buy exchange has enough quote asset (e.g., USDT)
	buyBalance, err := buyClient.GetBalance(quoteAsset)
	if err != nil {
		return fmt.Errorf("failed to get buy balance: %w", err)
	}

	if buyBalance.Free < amount {
		return fmt.Errorf("insufficient balance on %s: have %.2f %s, need %.2f",
			opp.ExchangeBuy, buyBalance.Free, quoteAsset, amount)
	}

	// Check sell exchange has enough base asset (e.g., BTC)
	sellBalance, err := sellClient.GetBalance(baseAsset)
	if err != nil {
		return fmt.Errorf("failed to get sell balance: %w", err)
	}

	if sellBalance.Free < quantity {
		return fmt.Errorf("insufficient balance on %s: have %.8f %s, need %.8f",
			opp.ExchangeSell, sellBalance.Free, baseAsset, quantity)
	}

	return nil
}

// placeBuyOrder places a buy order
func (e *Executor) placeBuyOrder(client exchange.Client, opp *models.ArbitrageOpportunity, quantity float64) (*exchange.Order, error) {
	req := &exchange.OrderRequest{
		Symbol:   opp.Pair,
		Side:     exchange.OrderSideBuy,
		Type:     exchange.OrderTypeMarket,
		Quantity: quantity,
	}

	return client.PlaceOrder(req)
}

// placeSellOrder places a sell order
func (e *Executor) placeSellOrder(client exchange.Client, opp *models.ArbitrageOpportunity, quantity float64) (*exchange.Order, error) {
	req := &exchange.OrderRequest{
		Symbol:   opp.Pair,
		Side:     exchange.OrderSideSell,
		Type:     exchange.OrderTypeMarket,
		Quantity: quantity,
	}

	return client.PlaceOrder(req)
}

// waitForOrderFill waits for order to be filled
func (e *Executor) waitForOrderFill(client exchange.Client, symbol, orderID string) (*exchange.Order, error) {
	timeout := time.After(e.orderTimeout)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	var lastOrder *exchange.Order

	for {
		select {
		case <-timeout:
			// Check if partially filled on timeout
			if lastOrder != nil && lastOrder.ExecutedQty > 0 {
				log.Printf("⚠️ Order timeout but partially filled: %.8f / %.8f (%.1f%%)",
					lastOrder.ExecutedQty, lastOrder.Quantity,
					(lastOrder.ExecutedQty/lastOrder.Quantity)*100)
				// Accept partial fill
				return lastOrder, nil
			}
			return nil, exchange.ErrOrderTimeout

		case <-ticker.C:
			order, err := client.GetOrder(symbol, orderID)
			if err != nil {
				return nil, err
			}

			lastOrder = order

			// Fully filled - success
			if order.Status == exchange.OrderStatusFilled {
				return order, nil
			}

			// Partially filled - continue waiting but will accept on timeout
			if order.Status == exchange.OrderStatusPartiallyFilled {
				log.Printf("⏳ Order partially filled: %.8f / %.8f (%.1f%%)",
					order.ExecutedQty, order.Quantity,
					(order.ExecutedQty/order.Quantity)*100)
				continue
			}

			// Failed statuses - check if anything was filled
			if order.Status == exchange.OrderStatusCanceled ||
				order.Status == exchange.OrderStatusRejected ||
				order.Status == exchange.OrderStatusExpired {
				// If partially filled before cancellation, use what we got
				if order.ExecutedQty > 0 {
					log.Printf("⚠️ Order %s but partially filled: %.8f", order.Status, order.ExecutedQty)
					return order, nil
				}
				return nil, fmt.Errorf("order %s: %s", orderID, order.Status)
			}
		}
	}
}

// createErrorResult creates a trade result for errors
func (e *Executor) createErrorResult(oppID uint, errorMsg string, startTime time.Time) *models.TradeResult {
	return &models.TradeResult{
		Success:         false,
		OpportunityID:   oppID,
		Error:           errorMsg,
		ExecutionTimeMs: int(time.Since(startTime).Milliseconds()),
		CompletedAt:     time.Now(),
	}
}

// createStuckTradeResult creates a trade result for stuck trades (buy filled but sell failed)
// This is CRITICAL for tracking assets that are stuck on one exchange
func (e *Executor) createStuckTradeResult(oppID uint, buyOrder *exchange.Order, sellOrder *exchange.Order, failureReason, errorMsg string, startTime time.Time) *models.TradeResult {
	result := &models.TradeResult{
		Success:         false,
		OpportunityID:   oppID,
		BuyOrderID:      buyOrder.OrderID,
		ExecutionTimeMs: int(time.Since(startTime).Milliseconds()),
		CompletedAt:     time.Now(),
	}

	if sellOrder != nil {
		result.SellOrderID = sellOrder.OrderID
	}

	// Calculate potential loss/profit based on executed quantity
	// This helps user understand the financial impact
	buyValue := buyOrder.ExecutedQty * buyOrder.Price
	result.ActualProfit = -buyValue // Potential loss if can't sell

	result.Error = fmt.Sprintf("STUCK TRADE - %s: %s. Buy order filled: %.8f. MANUAL INTERVENTION REQUIRED!",
		failureReason, errorMsg, buyOrder.ExecutedQty)

	return result
}

// getAssets returns base and quote assets from opportunity
// Prefers assets from server, falls back to parsing symbol
func getAssets(opp *models.ArbitrageOpportunity) (base, quote string) {
	// If server provides assets, use them (most reliable)
	if opp.BaseAsset != "" && opp.QuoteAsset != "" {
		return opp.BaseAsset, opp.QuoteAsset
	}

	// Fallback to parsing symbol
	return parseSymbol(opp.Pair)
}

// parseSymbol parses trading pair into base and quote assets
// Example: "BTCUSDT" -> "BTC", "USDT"
func parseSymbol(symbol string) (string, string) {
	// Try common quote currencies in order of likelihood
	commonQuotes := []string{"USDT", "USDC", "BUSD", "USD", "EUR", "BTC", "ETH"}

	for _, quote := range commonQuotes {
		if len(symbol) > len(quote) && symbol[len(symbol)-len(quote):] == quote {
			return symbol[:len(symbol)-len(quote)], quote
		}
	}

	// Fallback: assume last 4 chars are quote (not ideal but better than nothing)
	if len(symbol) > 4 {
		return symbol[:len(symbol)-4], symbol[len(symbol)-4:]
	}

	return symbol, "USDT"
}

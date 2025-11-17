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
		return e.createErrorResult(opp.ID, fmt.Sprintf("sell order failed: %v", err), startTime), err
	}

	log.Printf("✅ Sell order placed: %s", sellOrder.OrderID)

	// Step 5: Wait for sell order to fill
	sellOrder, err = e.waitForOrderFill(sellClient, opp.Pair, sellOrder.OrderID)
	if err != nil {
		// Try to cancel the order
		sellClient.CancelOrder(opp.Pair, sellOrder.OrderID)
		return e.createErrorResult(opp.ID, fmt.Sprintf("sell order not filled: %v", err), startTime), err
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
	// Extract base and quote assets from pair (e.g., "BTCUSDT" -> "BTC", "USDT")
	baseAsset, quoteAsset := parseSymbol(opp.Pair)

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

	for {
		select {
		case <-timeout:
			return nil, exchange.ErrOrderTimeout
		case <-ticker.C:
			order, err := client.GetOrder(symbol, orderID)
			if err != nil {
				return nil, err
			}

			if order.Status == exchange.OrderStatusFilled {
				return order, nil
			}

			if order.Status == exchange.OrderStatusCanceled ||
				order.Status == exchange.OrderStatusRejected ||
				order.Status == exchange.OrderStatusExpired {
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

// parseSymbol parses trading pair into base and quote assets
// Example: "BTCUSDT" -> "BTC", "USDT"
func parseSymbol(symbol string) (string, string) {
	// Simple implementation - assumes USDT as quote
	// In production, should use exchange info API
	if len(symbol) > 4 && symbol[len(symbol)-4:] == "USDT" {
		return symbol[:len(symbol)-4], "USDT"
	}
	if len(symbol) > 3 && symbol[len(symbol)-3:] == "USD" {
		return symbol[:len(symbol)-3], "USD"
	}
	if len(symbol) > 3 && symbol[len(symbol)-3:] == "BTC" {
		return symbol[:len(symbol)-3], "BTC"
	}

	// Fallback: assume last 4 chars are quote
	if len(symbol) > 4 {
		return symbol[:len(symbol)-4], symbol[len(symbol)-4:]
	}

	return symbol, "USDT"
}

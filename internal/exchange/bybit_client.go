package exchange

import (
	"fmt"
	"strconv"
	"time"

	"github.com/hirokisan/bybit/v2"
)

// BybitClient implements Client interface for Bybit
type BybitClient struct {
	client     *bybit.Client
	tradingFee float64
	connected  bool
}

// NewBybitClient creates a new Bybit client
func NewBybitClient(apiKey, secretKey string, tradingFee float64) *BybitClient {
	client := bybit.NewClient().WithAuth(apiKey, secretKey)

	return &BybitClient{
		client:     client,
		tradingFee: tradingFee,
		connected:  false,
	}
}

// GetName returns exchange name
func (b *BybitClient) GetName() string {
	return "bybit"
}

// ValidateKeys validates API keys
func (b *BybitClient) ValidateKeys() (*ValidationResult, error) {
	// Test API connection by getting wallet balance
	response, err := b.client.V5().Account().GetWalletBalance(bybit.AccountTypeV5UNIFIED, nil)
	if err != nil {
		return &ValidationResult{
			IsValid: false,
			Error:   err.Error(),
		}, nil
	}

	if response.RetCode != 0 {
		return &ValidationResult{
			IsValid: false,
			Error:   response.RetMsg,
		}, nil
	}

	// Extract balances
	balances := make(map[string]float64)
	if len(response.Result.List) > 0 {
		for _, coin := range response.Result.List[0].Coin {
			equity, _ := strconv.ParseFloat(coin.Equity, 64)
			if equity > 0 {
				balances[string(coin.Coin)] = equity
			}
		}
	}

	b.connected = true

	return &ValidationResult{
		IsValid:     true,
		Permissions: []string{"SPOT_TRADE", "UNIFIED_TRADE"},
		Balance:     balances,
	}, nil
}

// GetBalance returns balance for specific asset
func (b *BybitClient) GetBalance(asset string) (*Balance, error) {
	return WithRetry(func() (*Balance, error) {
		response, err := b.client.V5().Account().GetWalletBalance(bybit.AccountTypeV5UNIFIED, []bybit.Coin{bybit.Coin(asset)})
		if err != nil {
			return nil, err
		}

		if response.RetCode != 0 {
			return nil, fmt.Errorf("bybit API error: %s", response.RetMsg)
		}

		if len(response.Result.List) > 0 {
			for _, coin := range response.Result.List[0].Coin {
				if string(coin.Coin) == asset {
					equity, _ := strconv.ParseFloat(coin.Equity, 64)
					availableToWithdraw, _ := strconv.ParseFloat(coin.AvailableToWithdraw, 64)

					return &Balance{
						Asset:  asset,
						Free:   availableToWithdraw,
						Locked: equity - availableToWithdraw,
					}, nil
				}
			}
		}

		return &Balance{
			Asset:  asset,
			Free:   0,
			Locked: 0,
		}, nil
	}, DefaultRetryConfig())
}

// GetBalances returns all balances
func (b *BybitClient) GetBalances() (map[string]*Balance, error) {
	response, err := b.client.V5().Account().GetWalletBalance(bybit.AccountTypeV5UNIFIED, nil)
	if err != nil {
		return nil, err
	}

	if response.RetCode != 0 {
		return nil, fmt.Errorf("bybit API error: %s", response.RetMsg)
	}

	balances := make(map[string]*Balance)
	if len(response.Result.List) > 0 {
		for _, coin := range response.Result.List[0].Coin {
			equity, _ := strconv.ParseFloat(coin.Equity, 64)
			availableToWithdraw, _ := strconv.ParseFloat(coin.AvailableToWithdraw, 64)

			if equity > 0 {
				balances[string(coin.Coin)] = &Balance{
					Asset:  string(coin.Coin),
					Free:   availableToWithdraw,
					Locked: equity - availableToWithdraw,
				}
			}
		}
	}

	return balances, nil
}

// PlaceOrder places a new order
func (b *BybitClient) PlaceOrder(req *OrderRequest) (*Order, error) {
	return WithRetry(func() (*Order, error) {
		orderType := bybit.OrderTypeMarket
		if req.Type == OrderTypeLimit {
			orderType = bybit.OrderTypeLimit
		}

		side := bybit.SideBuy
		if req.Side == OrderSideSell {
			side = bybit.SideSell
		}

		createOrderParam := bybit.V5CreateOrderParam{
			Category:  bybit.CategoryV5Spot,
			Symbol:    bybit.SymbolV5(req.Symbol),
			Side:      side,
			OrderType: orderType,
			Qty:       fmt.Sprintf("%.8f", req.Quantity),
		}

		if req.Type == OrderTypeLimit {
			price := fmt.Sprintf("%.8f", req.Price)
			createOrderParam.Price = &price
		}

		response, err := b.client.V5().Order().CreateOrder(createOrderParam)
		if err != nil {
			return nil, fmt.Errorf("failed to place order: %w", err)
		}

		if response.RetCode != 0 {
			return nil, fmt.Errorf("bybit API error: %s", response.RetMsg)
		}

		return &Order{
			OrderID:     response.Result.OrderID,
			Symbol:      req.Symbol,
			Side:        req.Side,
			Type:        req.Type,
			Price:       req.Price,
			Quantity:    req.Quantity,
			ExecutedQty: 0,
			Status:      OrderStatusNew,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}, nil
	}, DefaultRetryConfig())
}

// GetOrder retrieves order status
func (b *BybitClient) GetOrder(symbol, orderID string) (*Order, error) {
	return WithRetry(func() (*Order, error) {
		symbolV5 := bybit.SymbolV5(symbol)

		// Try to get order from open orders first
		openOrdersResp, err := b.client.V5().Order().GetOpenOrders(bybit.V5GetOpenOrdersParam{
			Category: bybit.CategoryV5Spot,
			Symbol:   &symbolV5,
			OrderID:  &orderID,
		})

		if err == nil && openOrdersResp.RetCode == 0 && len(openOrdersResp.Result.List) > 0 {
			item := openOrdersResp.Result.List[0]
			return b.parseBybitOrderItem(item, symbol), nil
		}

		// If not found in open orders, check order history (completed/canceled orders)
		historyResp, err := b.client.V5().Order().GetHistoryOrders(bybit.V5GetHistoryOrdersParam{
			Category: bybit.CategoryV5Spot,
			Symbol:   &symbolV5,
			OrderID:  &orderID,
		})

		if err != nil {
			return nil, fmt.Errorf("failed to get order: %w", err)
		}

		if historyResp.RetCode != 0 {
			return nil, fmt.Errorf("bybit API error: %s", historyResp.RetMsg)
		}

		if len(historyResp.Result.List) == 0 {
			return nil, fmt.Errorf("order not found: %s", orderID)
		}

		item := historyResp.Result.List[0]
		return b.parseBybitOrderItem(item, symbol), nil
	}, DefaultRetryConfig())
}

// parseBybitOrderItem converts Bybit V5GetOrder to our Order type
func (b *BybitClient) parseBybitOrderItem(item bybit.V5GetOrder, symbol string) *Order {
	price, _ := strconv.ParseFloat(item.Price, 64)
	quantity, _ := strconv.ParseFloat(item.Qty, 64)
	executedQty, _ := strconv.ParseFloat(item.CumExecQty, 64)

	side := OrderSideBuy
	if item.Side == bybit.SideSell {
		side = OrderSideSell
	}

	orderType := OrderTypeMarket
	if item.OrderType == bybit.OrderTypeLimit {
		orderType = OrderTypeLimit
	}

	status := mapBybitStatus(item.OrderStatus)

	createdTime, _ := strconv.ParseInt(item.CreatedTime, 10, 64)
	updatedTime, _ := strconv.ParseInt(item.UpdatedTime, 10, 64)

	return &Order{
		OrderID:     item.OrderID,
		Symbol:      string(item.Symbol),
		Side:        side,
		Type:        orderType,
		Price:       price,
		Quantity:    quantity,
		ExecutedQty: executedQty,
		Status:      status,
		CreatedAt:   time.Unix(0, createdTime*int64(time.Millisecond)),
		UpdatedAt:   time.Unix(0, updatedTime*int64(time.Millisecond)),
	}
}

// CancelOrder cancels an order
func (b *BybitClient) CancelOrder(symbol, orderID string) error {
	response, err := b.client.V5().Order().CancelOrder(bybit.V5CancelOrderParam{
		Category: bybit.CategoryV5Spot,
		Symbol:   bybit.SymbolV5(symbol),
		OrderID:  &orderID,
	})
	if err != nil {
		return err
	}

	if response.RetCode != 0 {
		return fmt.Errorf("bybit API error: %s", response.RetMsg)
	}

	return nil
}

// GetTradingFee returns trading fee percentage
func (b *BybitClient) GetTradingFee() float64 {
	return b.tradingFee
}

// GetMinOrderSize returns minimum order size for symbol
func (b *BybitClient) GetMinOrderSize(symbol string) (float64, error) {
	// This would require fetching instrument info
	// For now, return a default value
	return 0.0001, nil
}

// IsConnected checks if client is connected
func (b *BybitClient) IsConnected() bool {
	return b.connected
}

// mapBybitStatus maps Bybit order status to our OrderStatus
func mapBybitStatus(status bybit.OrderStatus) OrderStatus {
	switch status {
	case bybit.OrderStatusNew:
		return OrderStatusNew
	case bybit.OrderStatusPartiallyFilled:
		return OrderStatusPartiallyFilled
	case bybit.OrderStatusFilled:
		return OrderStatusFilled
	case bybit.OrderStatusCancelled:
		return OrderStatusCanceled
	case bybit.OrderStatusRejected:
		return OrderStatusRejected
	default:
		return OrderStatusNew
	}
}

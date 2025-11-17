package exchange

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/adshao/go-binance/v2"
)

// BinanceClient implements Client interface for Binance
type BinanceClient struct {
	client     *binance.Client
	tradingFee float64
	connected  bool
}

// NewBinanceClient creates a new Binance client
func NewBinanceClient(apiKey, secretKey string, tradingFee float64) *BinanceClient {
	client := binance.NewClient(apiKey, secretKey)

	return &BinanceClient{
		client:     client,
		tradingFee: tradingFee,
		connected:  false,
	}
}

// GetName returns exchange name
func (b *BinanceClient) GetName() string {
	return "binance"
}

// ValidateKeys validates API keys
func (b *BinanceClient) ValidateKeys() (*ValidationResult, error) {
	ctx := context.Background()

	// Test API connection by getting account info
	account, err := b.client.NewGetAccountService().Do(ctx)
	if err != nil {
		return &ValidationResult{
			IsValid: false,
			Error:   err.Error(),
		}, nil
	}

	// Extract balances
	balances := make(map[string]float64)
	for _, balance := range account.Balances {
		free, _ := strconv.ParseFloat(balance.Free, 64)
		if free > 0 {
			balances[balance.Asset] = free
		}
	}

	// Check permissions
	permissions := []string{}
	if account.CanTrade {
		permissions = append(permissions, "SPOT_TRADE")
	}
	if account.CanWithdraw {
		permissions = append(permissions, "WITHDRAW")
	}
	if account.CanDeposit {
		permissions = append(permissions, "DEPOSIT")
	}

	b.connected = true

	return &ValidationResult{
		IsValid:     true,
		Permissions: permissions,
		Balance:     balances,
	}, nil
}

// GetBalance returns balance for specific asset
func (b *BinanceClient) GetBalance(asset string) (*Balance, error) {
	return WithRetry(func() (*Balance, error) {
		ctx := context.Background()

		account, err := b.client.NewGetAccountService().Do(ctx)
		if err != nil {
			return nil, err
		}

		for _, balance := range account.Balances {
			if balance.Asset == asset {
				free, _ := strconv.ParseFloat(balance.Free, 64)
				locked, _ := strconv.ParseFloat(balance.Locked, 64)

				return &Balance{
					Asset:  asset,
					Free:   free,
					Locked: locked,
				}, nil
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
func (b *BinanceClient) GetBalances() (map[string]*Balance, error) {
	ctx := context.Background()

	account, err := b.client.NewGetAccountService().Do(ctx)
	if err != nil {
		return nil, err
	}

	balances := make(map[string]*Balance)
	for _, balance := range account.Balances {
		free, _ := strconv.ParseFloat(balance.Free, 64)
		locked, _ := strconv.ParseFloat(balance.Locked, 64)

		if free > 0 || locked > 0 {
			balances[balance.Asset] = &Balance{
				Asset:  balance.Asset,
				Free:   free,
				Locked: locked,
			}
		}
	}

	return balances, nil
}

// PlaceOrder places a new order
func (b *BinanceClient) PlaceOrder(req *OrderRequest) (*Order, error) {
	return WithRetry(func() (*Order, error) {
		ctx := context.Background()

		orderService := b.client.NewCreateOrderService().
			Symbol(req.Symbol).
			Side(binance.SideType(req.Side)).
			Type(binance.OrderType(req.Type)).
			Quantity(fmt.Sprintf("%.8f", req.Quantity))

		if req.Type == OrderTypeLimit {
			orderService = orderService.
				Price(fmt.Sprintf("%.8f", req.Price)).
				TimeInForce(binance.TimeInForceTypeGTC)
		}

		response, err := orderService.Do(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to place order: %w", err)
		}

		executedQty, _ := strconv.ParseFloat(response.ExecutedQuantity, 64)
		price, _ := strconv.ParseFloat(response.Price, 64)

		return &Order{
			OrderID:     strconv.FormatInt(response.OrderID, 10),
			Symbol:      response.Symbol,
			Side:        OrderSide(response.Side),
			Type:        OrderType(response.Type),
			Price:       price,
			Quantity:    req.Quantity,
			ExecutedQty: executedQty,
			Status:      OrderStatus(response.Status),
			CreatedAt:   time.Unix(0, response.TransactTime*int64(time.Millisecond)),
			UpdatedAt:   time.Unix(0, response.TransactTime*int64(time.Millisecond)),
		}, nil
	}, DefaultRetryConfig())
}

// GetOrder retrieves order status
func (b *BinanceClient) GetOrder(symbol, orderID string) (*Order, error) {
	return WithRetry(func() (*Order, error) {
		ctx := context.Background()

		orderIDInt, err := strconv.ParseInt(orderID, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid order ID: %w", err)
		}

		response, err := b.client.NewGetOrderService().
			Symbol(symbol).
			OrderID(orderIDInt).
			Do(ctx)
		if err != nil {
			return nil, err
		}

		executedQty, _ := strconv.ParseFloat(response.ExecutedQuantity, 64)
		price, _ := strconv.ParseFloat(response.Price, 64)
		quantity, _ := strconv.ParseFloat(response.OrigQuantity, 64)

		return &Order{
			OrderID:     strconv.FormatInt(response.OrderID, 10),
			Symbol:      response.Symbol,
			Side:        OrderSide(response.Side),
			Type:        OrderType(response.Type),
			Price:       price,
			Quantity:    quantity,
			ExecutedQty: executedQty,
			Status:      OrderStatus(response.Status),
			CreatedAt:   time.Unix(0, response.Time*int64(time.Millisecond)),
			UpdatedAt:   time.Unix(0, response.UpdateTime*int64(time.Millisecond)),
		}, nil
	}, DefaultRetryConfig())
}

// CancelOrder cancels an order
func (b *BinanceClient) CancelOrder(symbol, orderID string) error {
	ctx := context.Background()

	orderIDInt, err := strconv.ParseInt(orderID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid order ID: %w", err)
	}

	_, err = b.client.NewCancelOrderService().
		Symbol(symbol).
		OrderID(orderIDInt).
		Do(ctx)

	return err
}

// GetTradingFee returns trading fee percentage
func (b *BinanceClient) GetTradingFee() float64 {
	return b.tradingFee
}

// GetMinOrderSize returns minimum order size for symbol
func (b *BinanceClient) GetMinOrderSize(symbol string) (float64, error) {
	// This would require fetching exchange info
	// For now, return a default value
	return 0.0001, nil
}

// IsConnected checks if client is connected
func (b *BinanceClient) IsConnected() bool {
	return b.connected
}

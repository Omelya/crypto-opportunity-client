package exchange

import (
	"errors"
	"time"
)

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidSymbol       = errors.New("invalid trading symbol")
	ErrOrderFailed         = errors.New("order failed")
	ErrOrderTimeout        = errors.New("order timeout")
	ErrAPIKeyInvalid       = errors.New("API key invalid")
)

// OrderType represents the type of order
type OrderType string

const (
	OrderTypeMarket OrderType = "MARKET"
	OrderTypeLimit  OrderType = "LIMIT"
)

// OrderSide represents buy or sell
type OrderSide string

const (
	OrderSideBuy  OrderSide = "BUY"
	OrderSideSell OrderSide = "SELL"
)

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusNew             OrderStatus = "NEW"
	OrderStatusPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
	OrderStatusFilled          OrderStatus = "FILLED"
	OrderStatusCanceled        OrderStatus = "CANCELED"
	OrderStatusRejected        OrderStatus = "REJECTED"
	OrderStatusExpired         OrderStatus = "EXPIRED"
)

// Balance represents account balance
type Balance struct {
	Asset  string  `json:"asset"`
	Free   float64 `json:"free"`
	Locked float64 `json:"locked"`
}

// Order represents a trading order
type Order struct {
	OrderID       string      `json:"order_id"`
	Symbol        string      `json:"symbol"`
	Side          OrderSide   `json:"side"`
	Type          OrderType   `json:"type"`
	Price         float64     `json:"price"`
	Quantity      float64     `json:"quantity"`
	ExecutedQty   float64     `json:"executed_qty"`
	Status        OrderStatus `json:"status"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// OrderRequest represents an order request
type OrderRequest struct {
	Symbol   string    `json:"symbol"`
	Side     OrderSide `json:"side"`
	Type     OrderType `json:"type"`
	Quantity float64   `json:"quantity"`
	Price    float64   `json:"price,omitempty"` // For limit orders
}

// ValidationResult represents API key validation result
type ValidationResult struct {
	IsValid     bool              `json:"is_valid"`
	Permissions []string          `json:"permissions"`
	Balance     map[string]float64 `json:"balance"`
	Error       string            `json:"error,omitempty"`
}

// Client is the interface that all exchange clients must implement
type Client interface {
	// GetName returns the exchange name
	GetName() string

	// ValidateKeys validates API keys and permissions
	ValidateKeys() (*ValidationResult, error)

	// GetBalance returns account balance for specific asset
	GetBalance(asset string) (*Balance, error)

	// GetBalances returns all account balances
	GetBalances() (map[string]*Balance, error)

	// PlaceOrder places a new order
	PlaceOrder(req *OrderRequest) (*Order, error)

	// GetOrder retrieves order status
	GetOrder(symbol, orderID string) (*Order, error)

	// CancelOrder cancels an order
	CancelOrder(symbol, orderID string) error

	// GetTradingFee returns trading fee percentage
	GetTradingFee() float64

	// GetMinOrderSize returns minimum order size for symbol
	GetMinOrderSize(symbol string) (float64, error)

	// IsConnected checks if client is connected and API keys are valid
	IsConnected() bool
}

// Factory creates exchange clients
type Factory struct {
	clients map[string]Client
}

// NewFactory creates a new exchange factory
func NewFactory() *Factory {
	return &Factory{
		clients: make(map[string]Client),
	}
}

// RegisterClient registers an exchange client
func (f *Factory) RegisterClient(name string, client Client) {
	f.clients[name] = client
}

// GetClient returns an exchange client by name
func (f *Factory) GetClient(name string) (Client, error) {
	client, exists := f.clients[name]
	if !exists {
		return nil, errors.New("exchange not found")
	}
	return client, nil
}

// ListClients returns all registered exchange names
func (f *Factory) ListClients() []string {
	names := make([]string, 0, len(f.clients))
	for name := range f.clients {
		names = append(names, name)
	}
	return names
}

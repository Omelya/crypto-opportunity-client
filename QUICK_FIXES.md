# 🔧 Quick Fixes - Priority List

## 5-хвилинні фікси (можна зробити зараз)

### 1. Position ID Bug ⚡ (5 хв)
**Файл**: `internal/trading/position_manager.go:21`

```diff
- ID: string(rune(opp.ID)),
+ ID: fmt.Sprintf("%d", opp.ID),
```

### 2. Hardcoded Secret Key ⚡ (10 хв)
**Файли**: `cmd/client/main.go:247, 423`

```diff
- jwtManager = auth.NewJWTManager(tokenStore, "secret-key")
+ secretKey := os.Getenv("JWT_SECRET_KEY")
+ if secretKey == "" {
+     secretKey = "default-dev-key-change-in-prod"
+ }
+ jwtManager = auth.NewJWTManager(tokenStore, secretKey)
```

---

## 1-годинні фікси

### 3. Bybit GetOrder Implementation 🔧 (1 год)
**Файл**: `internal/exchange/bybit_client.go:185-198`

Потрібно реалізувати через V5 API (GetOpenOrders або GetOrderHistory)

### 4. Symbol Info від Сервера 🔧 (1 год)
**Файл**: `internal/models/types.go`

```go
type ArbitrageOpportunity struct {
    // ... existing fields
    BaseAsset  string `json:"base_asset"`   // "BTC"
    QuoteAsset string `json:"quote_asset"`  // "USDT"
}
```

Змінити parseSymbol на:
```go
func getAssets(opp *models.ArbitrageOpportunity) (base, quote string) {
    if opp.BaseAsset != "" && opp.QuoteAsset != "" {
        return opp.BaseAsset, opp.QuoteAsset
    }
    // Fallback to parsing
    return parseSymbol(opp.Pair)
}
```

---

## 3-годинні фікси

### 5. Partial Fill Handling 🔧 (3 год)

**Файл**: `internal/trading/executor.go`

```go
// Додати в Trade model
type Trade struct {
    // ... existing
    IsStuck      bool   `json:"is_stuck"`
    RecoveryData string `json:"recovery_data"` // JSON з деталями
}

// В executor після buy order:
if buyOrder.Status == exchange.OrderStatusFilled {
    // Continue with sell
} else {
    // Save stuck trade to DB
    stuckTrade := &models.Trade{
        OpportunityID: opp.ID,
        Status:        "stuck",
        IsStuck:       true,
        BuyOrderID:    buyOrder.OrderID,
        BuyExchange:   opp.ExchangeBuy,
        Amount:        buyOrder.ExecutedQty,
        // ... details
    }
    tradeHistory.Save(stuckTrade)

    // Alert user
    log.Printf("⚠️ STUCK TRADE: Buy filled but sell failed. Trade ID: %d", stuckTrade.ID)

    return nil, fmt.Errorf("stuck trade saved, manual intervention required")
}
```

**CLI команда для recovery**:
```go
// cmd/client/main.go
{
    Name:  "recover",
    Usage: "Recover stuck trade",
    Flags: []cli.Flag{
        &cli.UintFlag{Name: "trade-id", Required: true},
    },
    Action: cmdRecover,
}

func cmdRecover(c *cli.Context) error {
    tradeID := c.Uint("trade-id")
    trade, err := tradeHistory.GetByID(tradeID)

    // Get exchange client
    client := exchangeFactory.GetClient(trade.BuyExchange)

    // Try to sell
    sellOrder, err := client.PlaceOrder(&exchange.OrderRequest{
        Symbol:   trade.Pair,
        Side:     exchange.OrderSideSell,
        Type:     exchange.OrderTypeMarket,
        Quantity: trade.Amount,
    })

    // Update trade status
    // ...
}
```

### 6. Partial Order Fill Handling 🔧 (2 год)

**Файл**: `internal/trading/executor.go:177-197`

```go
func (e *Executor) waitForOrderFill(client exchange.Client, symbol, orderID string) (*exchange.Order, error) {
    timeout := time.After(e.orderTimeout)
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()

    for {
        select {
        case <-timeout:
            // Check if partially filled
            order, _ := client.GetOrder(symbol, orderID)
            if order.ExecutedQty > 0 {
                log.Printf("⚠️ Order partially filled: %.8f / %.8f",
                    order.ExecutedQty, order.Quantity)
                return order, nil // Use what was filled
            }
            return nil, exchange.ErrOrderTimeout

        case <-ticker.C:
            order, err := client.GetOrder(symbol, orderID)
            if err != nil {
                return nil, err
            }

            if order.Status == exchange.OrderStatusFilled {
                return order, nil
            }

            // NEW: Handle partial fill
            if order.Status == exchange.OrderStatusPartiallyFilled {
                // Wait a bit more, but accept if timeout
                continue
            }

            if order.Status == exchange.OrderStatusCanceled ||
                order.Status == exchange.OrderStatusRejected ||
                order.Status == exchange.OrderStatusExpired {
                // Check if anything was filled
                if order.ExecutedQty > 0 {
                    log.Printf("⚠️ Order %s but partially filled: %.8f",
                        order.Status, order.ExecutedQty)
                    return order, nil
                }
                return nil, fmt.Errorf("order %s: %s", orderID, order.Status)
            }
        }
    }
}
```

---

## 1-денні фікси

### 7. API Retry Logic 🔧 (1 день)

**Новий файл**: `internal/exchange/retry.go`

```go
package exchange

import (
    "math"
    "time"
)

type RetryConfig struct {
    MaxAttempts int
    BaseDelay   time.Duration
    MaxDelay    time.Duration
}

func WithRetry[T any](fn func() (T, error), cfg RetryConfig) (T, error) {
    var result T
    var err error

    for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
        result, err = fn()
        if err == nil {
            return result, nil
        }

        if attempt < cfg.MaxAttempts {
            delay := time.Duration(float64(cfg.BaseDelay) * math.Pow(2, float64(attempt-1)))
            if delay > cfg.MaxDelay {
                delay = cfg.MaxDelay
            }

            log.Printf("Attempt %d failed: %v. Retrying in %v...", attempt, err, delay)
            time.Sleep(delay)
        }
    }

    return result, fmt.Errorf("all %d attempts failed: %w", cfg.MaxAttempts, err)
}
```

**Використання в exchange clients**:

```go
func (b *BinanceClient) GetBalance(asset string) (*Balance, error) {
    return WithRetry(func() (*Balance, error) {
        // Original implementation
    }, RetryConfig{
        MaxAttempts: 3,
        BaseDelay:   1 * time.Second,
        MaxDelay:    10 * time.Second,
    })
}
```

### 8. Structured Logging 🔧 (1 день)

**Додати залежність**:
```bash
go get github.com/rs/zerolog
```

**Новий файл**: `internal/logger/logger.go`

```go
package logger

import (
    "os"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

func Init(logLevel string, logFile string) error {
    // Set level
    level, err := zerolog.ParseLevel(logLevel)
    if err != nil {
        level = zerolog.InfoLevel
    }
    zerolog.SetGlobalLevel(level)

    // Output
    if logFile != "" {
        file, err := os.OpenFile(logFile,
            os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
        if err != nil {
            return err
        }

        // Multi-writer: file + console
        multi := zerolog.MultiLevelWriter(
            zerolog.ConsoleWriter{Out: os.Stdout},
            file,
        )
        log.Logger = zerolog.New(multi).With().Timestamp().Logger()
    } else {
        log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
    }

    return nil
}
```

**Використання**:
```go
// Замість log.Printf
log.Info().
    Str("pair", opp.Pair).
    Str("buy_exchange", opp.ExchangeBuy).
    Str("sell_exchange", opp.ExchangeSell).
    Float64("profit_percent", opp.NetProfitPercent).
    Msg("Arbitrage opportunity received")

// Для помилок
log.Error().
    Err(err).
    Str("order_id", orderID).
    Msg("Failed to place order")
```

---

## Порядок Виконання

### Критичні (зробити першими):
1. ✅ Position ID Bug (5 хв)
2. ✅ Hardcoded Secret Key (10 хв)
3. ✅ Bybit GetOrder (1 год)
4. ✅ Partial Fill Handling (3 год)
5. ✅ Partial Order Fill (2 год)

**Разом: ~7 годин**

### Важливі (наступні):
6. ✅ Symbol Info від Сервера (1 год)
7. ✅ API Retry Logic (1 день)
8. ✅ Structured Logging (1 день)

**Разом: 2-3 дні**

---

## Після Фіксів

Проект буде готовий до:
- ✅ Testnet testing
- ✅ Manual testing з малими сумами
- ✅ Більш стабільна робота

Все ще потрібно:
- Unit tests (2-3 дні)
- Integration tests (2-3 дні)
- Monitoring (2-3 дні)

Потім можна production з обережними лімітами.

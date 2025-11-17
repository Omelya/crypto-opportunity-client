package app

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/Omelya/crypto_opportunity_client/internal/auth"
	"github.com/Omelya/crypto_opportunity_client/internal/config"
	"github.com/Omelya/crypto_opportunity_client/internal/exchange"
	"github.com/Omelya/crypto_opportunity_client/internal/logger"
	"github.com/Omelya/crypto_opportunity_client/internal/models"
	"github.com/Omelya/crypto_opportunity_client/internal/storage"
	"github.com/Omelya/crypto_opportunity_client/internal/trading"
	"github.com/Omelya/crypto_opportunity_client/internal/websocket"
)

// App struct
type App struct {
	ctx             context.Context
	cfg             *config.Config
	db              *storage.Database
	tradeHistory    *storage.TradeHistory
	stats           *storage.Statistics
	keyManager      *config.KeyManager
	jwtManager      *auth.JWTManager
	exchangeFactory *exchange.Factory
	bot             *trading.Bot
	wsClient        *websocket.Client
	wsHandler       *websocket.Handler
	isRunning       bool
	mu              sync.RWMutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// Startup is called when the app starts
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	logger.Log.Info().Msg("GUI Application started")

	// Initialize config if exists
	cfg, err := config.Load("")
	if err == nil {
		a.cfg = cfg
		logger.Log.Info().Msg("Configuration loaded")
	}
}

// DomReady is called after front-end resources have been loaded
func (a *App) DomReady(ctx context.Context) {
	logger.Log.Debug().Msg("DOM Ready")
}

// BeforeClose is called when the application is about to quit
func (a *App) BeforeClose(ctx context.Context) (prevent bool) {
	logger.Log.Info().Msg("Application closing")

	// Stop bot if running
	if a.isRunning {
		a.StopBot()
	}

	return false
}

// Shutdown is called at application termination
func (a *App) Shutdown(ctx context.Context) {
	logger.Log.Info().Msg("Application shutdown")

	// Cleanup
	if a.db != nil {
		a.db.Close()
	}
	if a.wsClient != nil {
		a.wsClient.Disconnect()
	}
}

// ===== Config Management =====

// InitConfig initializes the configuration
func (a *App) InitConfig() error {
	logger.Log.Info().Msg("Initializing configuration")

	cfg := config.GetDefaultConfig()
	if err := config.Save(cfg, config.GetConfigPath()); err != nil {
		logger.Log.Error().Err(err).Msg("Failed to save config")
		return fmt.Errorf("failed to save config: %w", err)
	}

	a.cfg = cfg
	logger.Log.Info().Str("path", config.GetConfigPath()).Msg("Configuration initialized")
	return nil
}

// GetConfig returns the current configuration
func (a *App) GetConfig() (*config.Config, error) {
	if a.cfg == nil {
		cfg, err := config.Load("")
		if err != nil {
			return nil, err
		}
		a.cfg = cfg
	}
	return a.cfg, nil
}

// UpdateConfig updates configuration settings
func (a *App) UpdateConfig(updates map[string]interface{}) error {
	if a.cfg == nil {
		return fmt.Errorf("configuration not loaded")
	}

	// Update specific fields
	if val, ok := updates["maxPositionSize"]; ok {
		if size, ok := val.(float64); ok {
			a.cfg.Trading.MaxPositionSize = size
		}
	}
	if val, ok := updates["maxDailyTrades"]; ok {
		if trades, ok := val.(float64); ok {
			a.cfg.Trading.MaxDailyTrades = int(trades)
		}
	}
	if val, ok := updates["maxDailyLoss"]; ok {
		if loss, ok := val.(float64); ok {
			a.cfg.Trading.MaxDailyLoss = loss
		}
	}
	if val, ok := updates["minProfitPercent"]; ok {
		if percent, ok := val.(float64); ok {
			a.cfg.Trading.MinProfitPercent = percent
		}
	}
	if val, ok := updates["autoExecute"]; ok {
		if auto, ok := val.(bool); ok {
			a.cfg.Trading.AutoExecute = auto
		}
	}

	// Save updated config
	if err := config.Save(a.cfg, config.GetConfigPath()); err != nil {
		logger.Log.Error().Err(err).Msg("Failed to save updated config")
		return err
	}

	logger.Log.Info().Msg("Configuration updated successfully")
	return nil
}

// ===== Authentication =====

// Login authenticates with Telegram
func (a *App) Login(telegramID int64) (map[string]interface{}, error) {
	logger.Log.Info().Int64("telegram_id", telegramID).Msg("Starting authentication")

	if a.cfg == nil {
		return nil, fmt.Errorf("configuration not initialized")
	}

	telegramAuth := auth.NewTelegramAuth(a.cfg.Server.APIURL)

	// Step 1: Init auth
	initResp, err := telegramAuth.InitAuth(telegramID)
	if err != nil {
		logger.Log.Error().Err(err).Msg("Failed to init auth")
		return nil, err
	}

	logger.Log.Info().
		Str("code", initResp.Code).
		Time("expires_at", initResp.ExpiresAt).
		Msg("Auth initiated")

	return map[string]interface{}{
		"message":   initResp.Message,
		"code":      initResp.Code,
		"expiresAt": initResp.ExpiresAt.Format("15:04:05"),
	}, nil
}

// VerifyLogin verifies the authentication code
func (a *App) VerifyLogin(telegramID int64, code string) error {
	logger.Log.Info().Int64("telegram_id", telegramID).Msg("Verifying authentication")

	if a.cfg == nil {
		return fmt.Errorf("configuration not initialized")
	}

	telegramAuth := auth.NewTelegramAuth(a.cfg.Server.APIURL)

	// Verify auth
	authResp, err := telegramAuth.VerifyAuth(telegramID, code)
	if err != nil {
		logger.Log.Error().Err(err).Msg("Failed to verify auth")
		return err
	}

	// Save token
	tokenStore, err := auth.NewKeyringTokenStore("crypto-client", "auth-token")
	if err != nil {
		return err
	}

	jwtSecret := os.Getenv("JWT_SECRET_KEY")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-key-change-in-production"
	}

	a.jwtManager = auth.NewJWTManager(tokenStore, jwtSecret)
	if err := a.jwtManager.SaveToken(authResp.Token); err != nil {
		logger.Log.Error().Err(err).Msg("Failed to save token")
		return err
	}

	logger.Log.Info().
		Int64("user_id", authResp.UserID).
		Time("expires_at", authResp.ExpiresAt).
		Msg("Authentication successful")

	return nil
}

// IsAuthenticated checks if user is authenticated
func (a *App) IsAuthenticated() bool {
	tokenStore, err := auth.NewKeyringTokenStore("crypto-client", "auth-token")
	if err != nil {
		return false
	}

	jwtSecret := os.Getenv("JWT_SECRET_KEY")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-key-change-in-production"
	}

	a.jwtManager = auth.NewJWTManager(tokenStore, jwtSecret)
	_, err = a.jwtManager.GetToken()
	return err == nil
}

// ===== Exchange Management =====

// AddExchange adds exchange credentials
func (a *App) AddExchange(name, apiKey, secret, passphrase string) error {
	logger.Log.Info().Str("exchange", name).Msg("Adding exchange")

	if a.keyManager == nil {
		km, err := config.NewKeyManager("crypto-client-keys")
		if err != nil {
			return err
		}
		a.keyManager = km
	}

	if err := a.keyManager.AddExchange(name, apiKey, secret, passphrase); err != nil {
		logger.Log.Error().Err(err).Str("exchange", name).Msg("Failed to add exchange")
		return err
	}

	logger.Log.Info().Str("exchange", name).Msg("Exchange added successfully")
	return nil
}

// ListExchanges returns list of configured exchanges
func (a *App) ListExchanges() ([]string, error) {
	if a.keyManager == nil {
		km, err := config.NewKeyManager("crypto-client-keys")
		if err != nil {
			return nil, err
		}
		a.keyManager = km
	}

	return a.keyManager.ListExchanges()
}

// RemoveExchange removes exchange credentials
func (a *App) RemoveExchange(name string) error {
	logger.Log.Info().Str("exchange", name).Msg("Removing exchange")

	if a.keyManager == nil {
		km, err := config.NewKeyManager("crypto-client-keys")
		if err != nil {
			return err
		}
		a.keyManager = km
	}

	if err := a.keyManager.RemoveExchange(name); err != nil {
		logger.Log.Error().Err(err).Str("exchange", name).Msg("Failed to remove exchange")
		return err
	}

	logger.Log.Info().Str("exchange", name).Msg("Exchange removed successfully")
	return nil
}

// ValidateExchange validates exchange API keys
func (a *App) ValidateExchange(name string) (bool, error) {
	logger.Log.Info().Str("exchange", name).Msg("Validating exchange")

	if a.keyManager == nil {
		km, err := config.NewKeyManager("crypto-client-keys")
		if err != nil {
			return false, err
		}
		a.keyManager = km
	}

	creds, err := a.keyManager.GetCredentials(name)
	if err != nil {
		return false, err
	}

	if a.exchangeFactory == nil {
		a.exchangeFactory = exchange.NewFactory()
	}

	var client exchange.Client
	switch name {
	case "binance":
		client = exchange.NewBinanceClient(creds.APIKey, creds.SecretKey, 0.1)
	case "bybit":
		client = exchange.NewBybitClient(creds.APIKey, creds.SecretKey, 0.1)
	default:
		return false, fmt.Errorf("unsupported exchange: %s", name)
	}

	a.exchangeFactory.RegisterClient(name, client)
	validator := exchange.NewValidator(a.exchangeFactory)

	result, err := validator.Validate(name)
	if err != nil {
		logger.Log.Error().Err(err).Str("exchange", name).Msg("Exchange validation failed")
		return false, err
	}

	logger.Log.Info().Str("exchange", name).Bool("valid", result.IsValid).Msg("Exchange validated")
	return result.IsValid, nil
}

// GetExchangeBalances returns balances for all exchanges
func (a *App) GetExchangeBalances() (map[string]map[string]float64, error) {
	if a.exchangeFactory == nil || a.keyManager == nil {
		return nil, fmt.Errorf("exchanges not initialized")
	}

	exchanges, err := a.keyManager.ListExchanges()
	if err != nil {
		return nil, err
	}

	balances := make(map[string]map[string]float64)
	for _, name := range exchanges {
		client, err := a.exchangeFactory.GetClient(name)
		if err != nil {
			continue
		}

		balance, err := client.GetBalance()
		if err != nil {
			logger.Log.Warn().Err(err).Str("exchange", name).Msg("Failed to get balance")
			continue
		}

		balances[name] = balance
	}

	return balances, nil
}

// ===== Trading Bot Control =====

// StartBot starts the trading bot
func (a *App) StartBot() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.isRunning {
		return fmt.Errorf("bot is already running")
	}

	logger.Log.Info().Msg("Starting trading bot")

	// Load config
	if a.cfg == nil {
		cfg, err := config.Load("")
		if err != nil {
			return fmt.Errorf("configuration not loaded")
		}
		a.cfg = cfg
	}

	// Initialize database
	if a.db == nil {
		db, err := storage.NewDatabase(a.cfg.Storage.DataDir)
		if err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		a.db = db
		a.tradeHistory = storage.NewTradeHistory(db.GetDB())
		a.stats = storage.NewStatistics(db.GetDB())
	}

	// Load auth token
	tokenStore, err := auth.NewKeyringTokenStore("crypto-client", "auth-token")
	if err != nil {
		return err
	}

	jwtSecret := os.Getenv("JWT_SECRET_KEY")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-key-change-in-production"
	}

	a.jwtManager = auth.NewJWTManager(tokenStore, jwtSecret)
	token, err := a.jwtManager.GetToken()
	if err != nil {
		return fmt.Errorf("not authenticated")
	}

	// Initialize exchanges
	if a.keyManager == nil {
		km, err := config.NewKeyManager("crypto-client-keys")
		if err != nil {
			return err
		}
		a.keyManager = km
	}

	if a.exchangeFactory == nil {
		a.exchangeFactory = exchange.NewFactory()
	}

	// Load exchange credentials
	exchanges, _ := a.keyManager.ListExchanges()
	for _, name := range exchanges {
		creds, err := a.keyManager.GetCredentials(name)
		if err != nil {
			continue
		}

		var client exchange.Client
		switch name {
		case "binance":
			client = exchange.NewBinanceClient(creds.APIKey, creds.SecretKey, a.cfg.Exchanges.Binance.TradingFee)
		case "bybit":
			client = exchange.NewBybitClient(creds.APIKey, creds.SecretKey, a.cfg.Exchanges.Bybit.TradingFee)
		}

		if client != nil {
			a.exchangeFactory.RegisterClient(name, client)
			logger.Log.Info().Str("exchange", name).Msg("Exchange registered")
		}
	}

	// Initialize trading bot
	a.bot = trading.NewBot(a.cfg, a.exchangeFactory)

	// Set callbacks
	a.bot.OnTradeComplete(func(result *models.TradeResult) {
		a.tradeHistory.SaveTradeResult(result)
		if a.wsHandler != nil {
			a.wsHandler.SendTradeResult(result)
		}

		// Emit event to frontend
		runtime.EventsEmit(a.ctx, "trade:complete", result)
	})

	// Start bot
	if err := a.bot.Start(); err != nil {
		return fmt.Errorf("failed to start bot: %w", err)
	}

	// Initialize WebSocket client
	a.wsClient = websocket.NewClient(a.cfg.Server.URL, token)
	a.wsHandler = websocket.NewHandler(a.wsClient)

	// Set arbitrage handler
	a.wsHandler.OnArbitrage(func(opp *models.ArbitrageOpportunity) error {
		// Emit opportunity to frontend
		runtime.EventsEmit(a.ctx, "arbitrage:opportunity", opp)
		return a.bot.ProcessOpportunity(opp)
	})

	// Connect to server
	if err := a.wsClient.Connect(); err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}

	a.isRunning = true
	logger.Log.Info().Msg("Trading bot started successfully")

	// Emit status update to frontend
	runtime.EventsEmit(a.ctx, "bot:status", map[string]interface{}{
		"running": true,
		"message": "Trading bot is running",
	})

	return nil
}

// StopBot stops the trading bot
func (a *App) StopBot() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.isRunning {
		return fmt.Errorf("bot is not running")
	}

	logger.Log.Info().Msg("Stopping trading bot")

	if a.bot != nil {
		a.bot.Stop()
	}

	if a.wsClient != nil {
		a.wsClient.Disconnect()
	}

	a.isRunning = false
	logger.Log.Info().Msg("Trading bot stopped")

	// Emit status update to frontend
	runtime.EventsEmit(a.ctx, "bot:status", map[string]interface{}{
		"running": false,
		"message": "Trading bot stopped",
	})

	return nil
}

// GetBotStatus returns current bot status
func (a *App) GetBotStatus() map[string]interface{} {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return map[string]interface{}{
		"running": a.isRunning,
		"connected": a.wsClient != nil && a.isRunning,
	}
}

// ===== Statistics =====

// GetStatistics returns trading statistics for a period
func (a *App) GetStatistics(period string) (*models.Statistics, error) {
	if a.db == nil {
		cfg, err := config.Load("")
		if err != nil {
			return nil, err
		}

		db, err := storage.NewDatabase(cfg.Storage.DataDir)
		if err != nil {
			return nil, err
		}
		a.db = db
		a.stats = storage.NewStatistics(db.GetDB())
	}

	var stats *models.Statistics
	var err error

	switch period {
	case "today":
		stats, err = a.stats.GetToday()
	case "week":
		stats, err = a.stats.GetThisWeek()
	case "month":
		stats, err = a.stats.GetThisMonth()
	default:
		stats, err = a.stats.GetOverall()
	}

	return stats, err
}

// GetTradeHistory returns recent trade history
func (a *App) GetTradeHistory(limit int) ([]*models.TradeResult, error) {
	if a.db == nil {
		cfg, err := config.Load("")
		if err != nil {
			return nil, err
		}

		db, err := storage.NewDatabase(cfg.Storage.DataDir)
		if err != nil {
			return nil, err
		}
		a.db = db
		a.tradeHistory = storage.NewTradeHistory(db.GetDB())
	}

	return a.tradeHistory.GetLatest(limit)
}

// GetDailyStats returns daily statistics for charts
func (a *App) GetDailyStats(days int) ([]map[string]interface{}, error) {
	if a.db == nil {
		cfg, err := config.Load("")
		if err != nil {
			return nil, err
		}

		db, err := storage.NewDatabase(cfg.Storage.DataDir)
		if err != nil {
			return nil, err
		}
		a.db = db
	}

	// Get daily statistics from database
	var results []map[string]interface{}

	for i := days - 1; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i)
		dateStr := date.Format("2006-01-02")

		results = append(results, map[string]interface{}{
			"date":   dateStr,
			"profit": 0.0, // Would calculate from actual trades
			"trades": 0,
		})
	}

	return results, nil
}

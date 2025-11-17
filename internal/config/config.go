package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// Config represents application configuration
type Config struct {
	Client        ClientConfig        `mapstructure:"client"`
	Server        ServerConfig        `mapstructure:"server"`
	Trading       TradingConfig       `mapstructure:"trading"`
	Risk          RiskConfig          `mapstructure:"risk"`
	Exchanges     ExchangesConfig     `mapstructure:"exchanges"`
	Notifications NotificationsConfig `mapstructure:"notifications"`
	Storage       StorageConfig       `mapstructure:"storage"`
}

// ClientConfig represents client configuration
type ClientConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
	UserID  uint   `mapstructure:"user_id"`
}

// ServerConfig represents server connection configuration
type ServerConfig struct {
	URL                 string        `mapstructure:"url"`
	APIURL              string        `mapstructure:"api_url"`
	Timeout             time.Duration `mapstructure:"timeout"`
	ReconnectDelay      time.Duration `mapstructure:"reconnect_delay"`
	MaxReconnectAttempts int           `mapstructure:"max_reconnect_attempts"`
}

// TradingConfig represents trading configuration
type TradingConfig struct {
	Enabled         bool    `mapstructure:"enabled"`
	AutoExecute     bool    `mapstructure:"auto_execute"`
	MaxPositionSize float64 `mapstructure:"max_position_size"`
	MaxDailyTrades  int     `mapstructure:"max_daily_trades"`
	MaxDailyLoss    float64 `mapstructure:"max_daily_loss"`
	MinProfitPercent float64 `mapstructure:"min_profit_percent"`
}

// RiskConfig represents risk management configuration
type RiskConfig struct {
	MaxSlippage     float64 `mapstructure:"max_slippage"`
	OrderTimeout    int     `mapstructure:"order_timeout"`
	UseLimitOrders  bool    `mapstructure:"use_limit_orders"`
}

// ExchangesConfig represents exchange configurations
type ExchangesConfig struct {
	Binance ExchangeConfig `mapstructure:"binance"`
	Bybit   ExchangeConfig `mapstructure:"bybit"`
	OKX     ExchangeConfig `mapstructure:"okx"`
}

// ExchangeConfig represents individual exchange configuration
type ExchangeConfig struct {
	Enabled    bool    `mapstructure:"enabled"`
	TradingFee float64 `mapstructure:"trading_fee"`
}

// NotificationsConfig represents notification configuration
type NotificationsConfig struct {
	TelegramEnabled     bool  `mapstructure:"telegram_enabled"`
	TelegramChatID      int64 `mapstructure:"telegram_chat_id"`
	NotifyOnTrade       bool  `mapstructure:"notify_on_trade"`
	NotifyOnError       bool  `mapstructure:"notify_on_error"`
	NotifyDailySummary  bool  `mapstructure:"notify_daily_summary"`
}

// StorageConfig represents storage configuration
type StorageConfig struct {
	DataDir          string `mapstructure:"data_dir"`
	TradeHistoryDays int    `mapstructure:"trade_history_days"`
}

// Load loads configuration from file
func Load(configPath string) (*Config, error) {
	v := viper.New()

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// Default config locations
		v.SetConfigName("client_config")
		v.SetConfigType("yaml")
		v.AddConfigPath("./configs")
		v.AddConfigPath(getDefaultConfigDir())
		v.AddConfigPath(".")
	}

	// Set defaults
	setDefaults(v)

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; use defaults
			return getDefaultConfig(), nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

// Save saves configuration to file
func Save(config *Config, configPath string) error {
	v := viper.New()

	// Marshal config to map
	v.Set("client", config.Client)
	v.Set("server", config.Server)
	v.Set("trading", config.Trading)
	v.Set("risk", config.Risk)
	v.Set("exchanges", config.Exchanges)
	v.Set("notifications", config.Notifications)
	v.Set("storage", config.Storage)

	if configPath == "" {
		configPath = filepath.Join(getDefaultConfigDir(), "client_config.yaml")
	}

	// Ensure directory exists
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	return v.WriteConfigAs(configPath)
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// Client
	v.SetDefault("client.name", "Crypto Trading Client")
	v.SetDefault("client.version", "1.0.0")
	v.SetDefault("client.user_id", 0)

	// Server
	v.SetDefault("server.url", "wss://api.yourserver.com/v1/client/ws")
	v.SetDefault("server.api_url", "https://api.yourserver.com")
	v.SetDefault("server.timeout", "30s")
	v.SetDefault("server.reconnect_delay", "5s")
	v.SetDefault("server.max_reconnect_attempts", 10)

	// Trading
	v.SetDefault("trading.enabled", true)
	v.SetDefault("trading.auto_execute", false) // Safe default
	v.SetDefault("trading.max_position_size", 1000.0)
	v.SetDefault("trading.max_daily_trades", 20)
	v.SetDefault("trading.max_daily_loss", 100.0)
	v.SetDefault("trading.min_profit_percent", 0.3)

	// Risk
	v.SetDefault("risk.max_slippage", 0.5)
	v.SetDefault("risk.order_timeout", 30)
	v.SetDefault("risk.use_limit_orders", false)

	// Exchanges
	v.SetDefault("exchanges.binance.enabled", true)
	v.SetDefault("exchanges.binance.trading_fee", 0.1)
	v.SetDefault("exchanges.bybit.enabled", true)
	v.SetDefault("exchanges.bybit.trading_fee", 0.1)
	v.SetDefault("exchanges.okx.enabled", true)
	v.SetDefault("exchanges.okx.trading_fee", 0.1)

	// Notifications
	v.SetDefault("notifications.telegram_enabled", false)
	v.SetDefault("notifications.telegram_chat_id", 0)
	v.SetDefault("notifications.notify_on_trade", true)
	v.SetDefault("notifications.notify_on_error", true)
	v.SetDefault("notifications.notify_daily_summary", true)

	// Storage
	v.SetDefault("storage.data_dir", getDefaultDataDir())
	v.SetDefault("storage.trade_history_days", 90)
}

// GetDefaultConfig returns default configuration (exported)
func GetDefaultConfig() *Config {
	return getDefaultConfig()
}

// getDefaultConfig returns default configuration
func getDefaultConfig() *Config {
	return &Config{
		Client: ClientConfig{
			Name:    "Crypto Trading Client",
			Version: "1.0.0",
			UserID:  0,
		},
		Server: ServerConfig{
			URL:                 "wss://api.yourserver.com/v1/client/ws",
			APIURL:              "https://api.yourserver.com",
			Timeout:             30 * time.Second,
			ReconnectDelay:      5 * time.Second,
			MaxReconnectAttempts: 10,
		},
		Trading: TradingConfig{
			Enabled:         true,
			AutoExecute:     false,
			MaxPositionSize: 1000.0,
			MaxDailyTrades:  20,
			MaxDailyLoss:    100.0,
			MinProfitPercent: 0.3,
		},
		Risk: RiskConfig{
			MaxSlippage:     0.5,
			OrderTimeout:    30,
			UseLimitOrders:  false,
		},
		Exchanges: ExchangesConfig{
			Binance: ExchangeConfig{Enabled: true, TradingFee: 0.1},
			Bybit:   ExchangeConfig{Enabled: true, TradingFee: 0.1},
			OKX:     ExchangeConfig{Enabled: true, TradingFee: 0.1},
		},
		Notifications: NotificationsConfig{
			TelegramEnabled:     false,
			TelegramChatID:      0,
			NotifyOnTrade:       true,
			NotifyOnError:       true,
			NotifyDailySummary:  true,
		},
		Storage: StorageConfig{
			DataDir:          getDefaultDataDir(),
			TradeHistoryDays: 90,
		},
	}
}

// getDefaultConfigDir returns default config directory
func getDefaultConfigDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ".crypto-client"
	}
	return filepath.Join(homeDir, ".crypto-client")
}

// getDefaultDataDir returns default data directory
func getDefaultDataDir() string {
	return getDefaultConfigDir()
}

// GetConfigPath returns the config file path
func GetConfigPath() string {
	return filepath.Join(getDefaultConfigDir(), "client_config.yaml")
}

// Validate validates configuration
func (c *Config) Validate() error {
	if c.Server.URL == "" {
		return fmt.Errorf("server URL is required")
	}

	if c.Trading.MaxPositionSize <= 0 {
		return fmt.Errorf("max position size must be positive")
	}

	if c.Trading.MaxDailyLoss < 0 {
		return fmt.Errorf("max daily loss cannot be negative")
	}

	if c.Trading.MinProfitPercent < 0 {
		return fmt.Errorf("min profit percent cannot be negative")
	}

	return nil
}

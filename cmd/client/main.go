package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/urfave/cli/v2"

	"github.com/Omelya/crypto_opportunity_client/internal/auth"
	"github.com/Omelya/crypto_opportunity_client/internal/config"
	"github.com/Omelya/crypto_opportunity_client/internal/exchange"
	"github.com/Omelya/crypto_opportunity_client/internal/logger"
	"github.com/Omelya/crypto_opportunity_client/internal/models"
	"github.com/Omelya/crypto_opportunity_client/internal/storage"
	"github.com/Omelya/crypto_opportunity_client/internal/trading"
	"github.com/Omelya/crypto_opportunity_client/internal/websocket"
)

const (
	appName    = "Premium Trading Client"
	appVersion = "1.0.0"
)

var (
	cfg            *config.Config
	db             *storage.Database
	tradeHistory   *storage.TradeHistory
	stats          *storage.Statistics
	keyManager     *config.KeyManager
	jwtManager     *auth.JWTManager
	exchangeFactory *exchange.Factory
	bot            *trading.Bot
	wsClient       *websocket.Client
	wsHandler      *websocket.Handler
)

func main() {
	// Initialize logger
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	logConfig := logger.Config{
		Level:      logLevel,
		Console:    true,
		File:       true,
		FilePath:   "logs/premium-client.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
		Compress:   true,
	}

	if err := logger.Init(logConfig); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	logger.Log.Info().
		Str("version", appVersion).
		Msg("Starting Premium Trading Client")

	app := &cli.App{
		Name:    appName,
		Version: appVersion,
		Usage:   "Premium crypto trading client with arbitrage automation",
		Commands: []*cli.Command{
			{
				Name:  "init",
				Usage: "Initialize client configuration",
				Action: cmdInit,
			},
			{
				Name:  "login",
				Usage: "Authenticate with Telegram",
				Flags: []cli.Flag{
					&cli.Int64Flag{
						Name:     "telegram-id",
						Aliases:  []string{"t"},
						Usage:    "Your Telegram user ID",
						Required: true,
					},
				},
				Action: cmdLogin,
			},
			{
				Name:  "exchange",
				Usage: "Manage exchange API keys",
				Subcommands: []*cli.Command{
					{
						Name:  "add",
						Usage: "Add exchange credentials",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "name",
								Aliases:  []string{"n"},
								Usage:    "Exchange name (binance, bybit, okx)",
								Required: true,
							},
							&cli.StringFlag{
								Name:     "api-key",
								Aliases:  []string{"k"},
								Usage:    "API key",
								Required: true,
							},
							&cli.StringFlag{
								Name:     "secret",
								Aliases:  []string{"s"},
								Usage:    "Secret key",
								Required: true,
							},
							&cli.StringFlag{
								Name:    "passphrase",
								Aliases: []string{"p"},
								Usage:   "Passphrase (for OKX)",
							},
						},
						Action: cmdExchangeAdd,
					},
					{
						Name:  "list",
						Usage: "List configured exchanges",
						Action: cmdExchangeList,
					},
					{
						Name:  "validate",
						Usage: "Validate exchange API keys",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:    "name",
								Aliases: []string{"n"},
								Usage:   "Exchange name (leave empty to validate all)",
							},
						},
						Action: cmdExchangeValidate,
					},
					{
						Name:  "remove",
						Usage: "Remove exchange credentials",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "name",
								Aliases:  []string{"n"},
								Usage:    "Exchange name",
								Required: true,
							},
						},
						Action: cmdExchangeRemove,
					},
				},
			},
			{
				Name:  "start",
				Usage: "Start trading bot",
				Action: cmdStart,
			},
			{
				Name:  "status",
				Usage: "Show bot status",
				Action: cmdStatus,
			},
			{
				Name:  "stats",
				Usage: "Show trading statistics",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "period",
						Aliases: []string{"p"},
						Usage:   "Period: today, week, month, all",
						Value:   "all",
					},
				},
				Action: cmdStats,
			},
			{
				Name:  "history",
				Usage: "Show trade history",
				Flags: []cli.Flag{
					&cli.IntFlag{
						Name:    "limit",
						Aliases: []string{"l"},
						Usage:   "Number of trades to show",
						Value:   20,
					},
				},
				Action: cmdHistory,
			},
			{
				Name:  "config",
				Usage: "Manage configuration",
				Subcommands: []*cli.Command{
					{
						Name:  "show",
						Usage: "Show current configuration",
						Action: cmdConfigShow,
					},
					{
						Name:  "set",
						Usage: "Set configuration value",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "key",
								Aliases:  []string{"k"},
								Usage:    "Configuration key (e.g., trading.max_position_size)",
								Required: true,
							},
							&cli.StringFlag{
								Name:     "value",
								Aliases:  []string{"v"},
								Usage:    "Configuration value",
								Required: true,
							},
						},
						Action: cmdConfigSet,
					},
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func cmdInit(c *cli.Context) error {
	fmt.Println("🚀 Initializing Premium Trading Client...")

	// Load or create default config
	cfg, err := config.Load("")
	if err != nil {
		cfg = config.GetDefaultConfig()
	}

	// Save config
	if err := config.Save(cfg, config.GetConfigPath()); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✅ Configuration initialized at: %s\n", config.GetConfigPath())
	fmt.Println("\n📝 Next steps:")
	fmt.Println("   1. Run 'premium-client login --telegram-id YOUR_ID' to authenticate")
	fmt.Println("   2. Add exchange API keys using 'premium-client exchange add'")
	fmt.Println("   3. Start trading with 'premium-client start'")

	return nil
}

func cmdLogin(c *cli.Context) error {
	telegramID := c.Int64("telegram-id")

	fmt.Printf("🔐 Authenticating with Telegram (ID: %d)...\n", telegramID)

	// Load config
	var err error
	cfg, err = config.Load("")
	if err != nil {
		return fmt.Errorf("config not found. Run 'premium-client init' first")
	}

	// Initialize Telegram auth
	telegramAuth := auth.NewTelegramAuth(cfg.Server.APIURL)

	// Step 1: Init auth
	initResp, err := telegramAuth.InitAuth(telegramID)
	if err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	fmt.Printf("✅ %s\n", initResp.Message)
	fmt.Printf("   Code: %s\n", initResp.Code)
	fmt.Printf("   Expires: %s\n", initResp.ExpiresAt.Format("15:04:05"))

	// Wait for user to confirm in Telegram
	fmt.Println("\n⏳ Waiting for confirmation (30s)...")
	time.Sleep(5 * time.Second)

	// Step 2: Verify auth
	authResp, err := telegramAuth.VerifyAuth(telegramID, initResp.Code)
	if err != nil {
		return fmt.Errorf("verification failed: %w", err)
	}

	// Save token
	tokenStore, err := auth.NewKeyringTokenStore("crypto-client", "auth-token")
	if err != nil {
		return fmt.Errorf("failed to create token store: %w", err)
	}

	// Get JWT secret from environment or use default for development
	jwtSecret := os.Getenv("JWT_SECRET_KEY")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-key-change-in-production"
		log.Println("⚠️  Using default JWT secret. Set JWT_SECRET_KEY environment variable in production!")
	}

	jwtManager = auth.NewJWTManager(tokenStore, jwtSecret)
	if err := jwtManager.SaveToken(authResp.Token); err != nil {
		return fmt.Errorf("failed to save token: %w", err)
	}

	fmt.Println("✅ Authentication successful!")
	fmt.Printf("   User ID: %d\n", authResp.UserID)
	fmt.Printf("   Token expires: %s\n", authResp.ExpiresAt.Format("2006-01-02 15:04:05"))

	return nil
}

func cmdExchangeAdd(c *cli.Context) error {
	name := c.String("name")
	apiKey := c.String("api-key")
	secret := c.String("secret")
	passphrase := c.String("passphrase")

	fmt.Printf("➕ Adding %s credentials...\n", name)

	// Initialize key manager
	var err error
	keyManager, err = config.NewKeyManager("crypto-client-keys")
	if err != nil {
		return fmt.Errorf("failed to initialize key manager: %w", err)
	}

	// Add credentials
	if err := keyManager.AddExchange(name, apiKey, secret, passphrase); err != nil {
		return fmt.Errorf("failed to add exchange: %w", err)
	}

	fmt.Printf("✅ %s credentials saved securely\n", name)
	fmt.Println("   Run 'premium-client exchange validate' to test the keys")

	return nil
}

func cmdExchangeList(c *cli.Context) error {
	keyManager, err := config.NewKeyManager("crypto-client-keys")
	if err != nil {
		return err
	}

	exchanges, err := keyManager.ListExchanges()
	if err != nil {
		return err
	}

	if len(exchanges) == 0 {
		fmt.Println("📭 No exchanges configured")
		return nil
	}

	fmt.Println("📊 Configured exchanges:")
	for _, exchange := range exchanges {
		fmt.Printf("   • %s\n", exchange)
	}

	return nil
}

func cmdExchangeValidate(c *cli.Context) error {
	name := c.String("name")

	keyManager, err := config.NewKeyManager("crypto-client-keys")
	if err != nil {
		return err
	}

	exchangeFactory = exchange.NewFactory()
	validator := exchange.NewValidator(exchangeFactory)

	if name != "" {
		// Validate specific exchange
		creds, err := keyManager.GetCredentials(name)
		if err != nil {
			return fmt.Errorf("exchange not found: %w", err)
		}

		// Create client
		var client exchange.Client
		switch name {
		case "binance":
			client = exchange.NewBinanceClient(creds.APIKey, creds.SecretKey, 0.1)
		case "bybit":
			client = exchange.NewBybitClient(creds.APIKey, creds.SecretKey, 0.1)
		default:
			return fmt.Errorf("unsupported exchange: %s", name)
		}

		exchangeFactory.RegisterClient(name, client)
		_, err = validator.Validate(name)
		return err
	}

	// Validate all exchanges
	fmt.Println("🔍 Validating all exchanges...")
	results := validator.ValidateAll()

	for exchange, result := range results {
		if result.IsValid {
			fmt.Printf("✅ %s: Valid\n", exchange)
		} else {
			fmt.Printf("❌ %s: %s\n", exchange, result.Error)
		}
	}

	return nil
}

func cmdExchangeRemove(c *cli.Context) error {
	name := c.String("name")

	keyManager, err := config.NewKeyManager("crypto-client-keys")
	if err != nil {
		return err
	}

	if err := keyManager.RemoveExchange(name); err != nil {
		return fmt.Errorf("failed to remove exchange: %w", err)
	}

	fmt.Printf("✅ %s credentials removed\n", name)
	return nil
}

func cmdStart(c *cli.Context) error {
	logger.Log.Info().Msg("Starting Premium Trading Client")
	fmt.Println("🚀 Starting Premium Trading Client...")

	// Load config
	var err error
	cfg, err = config.Load("")
	if err != nil {
		logger.Log.Error().Err(err).Msg("Failed to load config")
		return fmt.Errorf("config not found. Run 'premium-client init' first")
	}
	logger.Log.Debug().Msg("Configuration loaded successfully")

	// Initialize database
	db, err = storage.NewDatabase(cfg.Storage.DataDir)
	if err != nil {
		logger.Log.Error().Err(err).Msg("Failed to initialize database")
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	logger.Log.Info().Str("data_dir", cfg.Storage.DataDir).Msg("Database initialized")

	tradeHistory = storage.NewTradeHistory(db.GetDB())
	stats = storage.NewStatistics(db.GetDB())

	// Load auth token
	tokenStore, err := auth.NewKeyringTokenStore("crypto-client", "auth-token")
	if err != nil {
		return fmt.Errorf("failed to load token store: %w", err)
	}

	// Get JWT secret from environment or use default for development
	jwtSecret := os.Getenv("JWT_SECRET_KEY")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-key-change-in-production"
	}

	jwtManager = auth.NewJWTManager(tokenStore, jwtSecret)
	token, err := jwtManager.GetToken()
	if err != nil {
		return fmt.Errorf("not authenticated. Run 'premium-client login' first")
	}

	// Initialize exchanges
	keyManager, err = config.NewKeyManager("crypto-client-keys")
	if err != nil {
		return fmt.Errorf("failed to initialize key manager: %w", err)
	}

	exchangeFactory = exchange.NewFactory()

	// Load exchange credentials
	exchanges, _ := keyManager.ListExchanges()
	logger.Log.Info().Int("count", len(exchanges)).Msg("Loading exchange credentials")

	for _, name := range exchanges {
		creds, err := keyManager.GetCredentials(name)
		if err != nil {
			logger.Log.Warn().Str("exchange", name).Err(err).Msg("Failed to load credentials")
			continue
		}

		var client exchange.Client
		switch name {
		case "binance":
			client = exchange.NewBinanceClient(creds.APIKey, creds.SecretKey, cfg.Exchanges.Binance.TradingFee)
		case "bybit":
			client = exchange.NewBybitClient(creds.APIKey, creds.SecretKey, cfg.Exchanges.Bybit.TradingFee)
		}

		if client != nil {
			exchangeFactory.RegisterClient(name, client)
			logger.Log.Info().Str("exchange", name).Msg("Exchange client registered")
			fmt.Printf("✅ Loaded %s exchange\n", name)
		}
	}

	// Initialize trading bot
	logger.Log.Info().Msg("Initializing trading bot")
	bot = trading.NewBot(cfg, exchangeFactory)

	// Set callbacks
	bot.OnTradeComplete(func(result *models.TradeResult) {
		tradeHistory.SaveTradeResult(result)
		if wsHandler != nil {
			wsHandler.SendTradeResult(result)
		}
	})

	// Start bot
	if err := bot.Start(); err != nil {
		return fmt.Errorf("failed to start bot: %w", err)
	}

	// Initialize WebSocket client
	wsClient = websocket.NewClient(cfg.Server.URL, token)
	wsHandler = websocket.NewHandler(wsClient)

	// Set arbitrage handler
	wsHandler.OnArbitrage(func(opp *models.ArbitrageOpportunity) error {
		return bot.ProcessOpportunity(opp)
	})

	// Connect to server
	if err := wsClient.Connect(); err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}

	logger.Log.Info().Msg("Connected to server successfully")
	logger.Log.Info().Msg("Trading bot is running. Press Ctrl+C to stop")

	fmt.Println("✅ Connected to server")
	fmt.Println("🤖 Trading bot is running...")
	fmt.Println("   Press Ctrl+C to stop")

	// Wait for interrupt signal with graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigChan

	logger.Log.Info().
		Str("signal", sig.String()).
		Msg("Received shutdown signal, initiating graceful shutdown")

	fmt.Println("\n🛑 Shutting down gracefully...")

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown components in order
	shutdownComplete := make(chan struct{})
	go func() {
		// Stop accepting new trades
		logger.Log.Info().Msg("Stopping trading bot")
		bot.Stop()

		// Disconnect WebSocket
		logger.Log.Info().Msg("Disconnecting from server")
		wsClient.Disconnect()

		// Close database
		logger.Log.Info().Msg("Closing database connection")
		db.Close()

		close(shutdownComplete)
	}()

	// Wait for graceful shutdown or timeout
	select {
	case <-shutdownComplete:
		logger.Log.Info().Msg("Graceful shutdown completed successfully")
		fmt.Println("✅ Shutdown complete")
	case <-shutdownCtx.Done():
		logger.Log.Warn().Msg("Shutdown timeout exceeded, forcing exit")
		fmt.Println("⚠️  Shutdown timeout - forcing exit")
	}

	return nil
}

func cmdStatus(c *cli.Context) error {
	fmt.Println("📊 Bot Status")
	fmt.Println("   Status: Running") // Simplified for now
	return nil
}

func cmdStats(c *cli.Context) error {
	period := c.String("period")

	// Initialize database
	cfg, err := config.Load("")
	if err != nil {
		return err
	}

	db, err = storage.NewDatabase(cfg.Storage.DataDir)
	if err != nil {
		return err
	}
	defer db.Close()

	stats = storage.NewStatistics(db.GetDB())

	var statistics *models.Statistics

	switch period {
	case "today":
		statistics, err = stats.GetToday()
	case "week":
		statistics, err = stats.GetThisWeek()
	case "month":
		statistics, err = stats.GetThisMonth()
	default:
		statistics, err = stats.GetOverall()
	}

	if err != nil {
		return err
	}

	// Display statistics
	fmt.Printf("\n📊 Trading Statistics (%s)\n", period)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Total Trades:      %d\n", statistics.TotalTrades)
	fmt.Printf("Successful:        %d (%.1f%%)\n", statistics.SuccessfulTrades, statistics.WinRate)
	fmt.Printf("Failed:            %d\n", statistics.FailedTrades)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Net Profit:        $%.2f\n", statistics.NetProfit)
	fmt.Printf("Average Profit:    $%.2f\n", statistics.AvgProfit)
	fmt.Printf("Best Trade:        $%.2f\n", statistics.BestTrade)
	fmt.Printf("Worst Trade:       $%.2f\n", statistics.WorstTrade)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	return nil
}

func cmdHistory(c *cli.Context) error {
	limit := c.Int("limit")

	// Initialize database
	cfg, err := config.Load("")
	if err != nil {
		return err
	}

	db, err = storage.NewDatabase(cfg.Storage.DataDir)
	if err != nil {
		return err
	}
	defer db.Close()

	tradeHistory = storage.NewTradeHistory(db.GetDB())

	trades, err := tradeHistory.GetLatest(limit)
	if err != nil {
		return err
	}

	if len(trades) == 0 {
		fmt.Println("📭 No trades found")
		return nil
	}

	fmt.Printf("\n📜 Trade History (last %d trades)\n\n", limit)

	for _, trade := range trades {
		status := "✅"
		if trade.Status != "completed" {
			status = "❌"
		}

		fmt.Printf("%s %s | %s → %s | Profit: $%.2f (%.2f%%) | %s\n",
			status,
			trade.Pair,
			trade.BuyExchange,
			trade.SellExchange,
			trade.ActualProfit,
			trade.ActualProfitPercent,
			trade.CreatedAt.Format("2006-01-02 15:04"),
		)
	}

	return nil
}

func cmdConfigShow(c *cli.Context) error {
	cfg, err := config.Load("")
	if err != nil {
		return err
	}

	fmt.Println("\n⚙️  Configuration")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Max Position Size:   $%.2f\n", cfg.Trading.MaxPositionSize)
	fmt.Printf("Max Daily Trades:    %d\n", cfg.Trading.MaxDailyTrades)
	fmt.Printf("Max Daily Loss:      $%.2f\n", cfg.Trading.MaxDailyLoss)
	fmt.Printf("Min Profit:          %.2f%%\n", cfg.Trading.MinProfitPercent)
	fmt.Printf("Auto Execute:        %v\n", cfg.Trading.AutoExecute)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	return nil
}

func cmdConfigSet(c *cli.Context) error {
	// Simplified - full implementation would parse key and update config
	fmt.Println("⚠️  Config set not yet implemented")
	return nil
}

package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"github.com/Omelya/crypto_opportunity_client/internal/app"
	"github.com/Omelya/crypto_opportunity_client/internal/logger"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	appName    = "Premium Trading Client"
	appVersion = "1.0.0"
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
		FilePath:   "logs/premium-client-gui.log",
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
		Msg("Starting Premium Trading Client GUI")

	// Create application instance
	application := app.NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:  fmt.Sprintf("%s v%s", appName, appVersion),
		Width:  1280,
		Height: 800,
		MinWidth:  1024,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        application.Startup,
		OnDomReady:       application.DomReady,
		OnBeforeClose:    application.BeforeClose,
		OnShutdown:       application.Shutdown,
		Bind: []interface{}{
			application,
		},
		// Windows platform specific options
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
		// Mac platform specific options
		Mac: &mac.Options{
			TitleBar: &mac.TitleBar{
				TitlebarAppearsTransparent: true,
				HideTitle:                  false,
				HideTitleBar:               false,
				FullSizeContent:            false,
				UseToolbar:                 false,
				HideToolbarSeparator:       true,
			},
			Appearance:           mac.NSAppearanceNameDarkAqua,
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
			About: &mac.AboutInfo{
				Title:   appName,
				Message: "Premium crypto trading client with arbitrage automation",
			},
		},
		Linux: &linux.Options{
			Icon: []byte{},
			WindowIsTranslucent: false,
		},
	})

	if err != nil {
		logger.Log.Fatal().Err(err).Msg("Failed to start application")
	}
}

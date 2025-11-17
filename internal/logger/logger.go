package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	// Global logger instance
	Log zerolog.Logger
)

// Config defines logger configuration
type Config struct {
	Level      string // debug, info, warn, error
	Console    bool   // Enable console output
	File       bool   // Enable file output
	FilePath   string // Log file path
	MaxSize    int    // Max size in MB before rotation
	MaxBackups int    // Max number of old log files
	MaxAge     int    // Max age in days
	Compress   bool   // Compress rotated files
}

// DefaultConfig returns default logger configuration
func DefaultConfig() Config {
	return Config{
		Level:      "info",
		Console:    true,
		File:       true,
		FilePath:   "logs/app.log",
		MaxSize:    100,  // 100 MB
		MaxBackups: 3,    // Keep 3 old files
		MaxAge:     28,   // 28 days
		Compress:   true, // Compress old logs
	}
}

// Init initializes the global logger with given configuration
func Init(cfg Config) error {
	// Parse log level
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	// Configure time format
	zerolog.TimeFieldFormat = time.RFC3339

	var writers []io.Writer

	// Console output
	if cfg.Console {
		consoleWriter := zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: "2006-01-02 15:04:05",
			NoColor:    false,
		}
		writers = append(writers, consoleWriter)
	}

	// File output with rotation
	if cfg.File {
		// Create logs directory if it doesn't exist
		logDir := filepath.Dir(cfg.FilePath)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return fmt.Errorf("failed to create log directory: %w", err)
		}

		fileWriter := &lumberjack.Logger{
			Filename:   cfg.FilePath,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}
		writers = append(writers, fileWriter)
	}

	// Create multi-writer
	var output io.Writer
	if len(writers) == 0 {
		output = os.Stdout
	} else if len(writers) == 1 {
		output = writers[0]
	} else {
		output = io.MultiWriter(writers...)
	}

	// Create logger
	Log = zerolog.New(output).With().Timestamp().Caller().Logger()

	Log.Info().
		Str("level", cfg.Level).
		Bool("console", cfg.Console).
		Bool("file", cfg.File).
		Str("file_path", cfg.FilePath).
		Msg("Logger initialized")

	return nil
}

// GetLogger returns the global logger instance
func GetLogger() *zerolog.Logger {
	return &Log
}

// Info logs an info message
func Info(msg string) *zerolog.Event {
	return Log.Info().Str("msg", msg)
}

// Debug logs a debug message
func Debug(msg string) *zerolog.Event {
	return Log.Debug().Str("msg", msg)
}

// Warn logs a warning message
func Warn(msg string) *zerolog.Event {
	return Log.Warn().Str("msg", msg)
}

// Error logs an error message
func Error(msg string) *zerolog.Event {
	return Log.Error().Str("msg", msg)
}

// Fatal logs a fatal message and exits
func Fatal(msg string) *zerolog.Event {
	return Log.Fatal().Str("msg", msg)
}

// WithFields creates a logger with additional fields
func WithFields(fields map[string]interface{}) zerolog.Logger {
	ctx := Log.With()
	for k, v := range fields {
		ctx = ctx.Interface(k, v)
	}
	return ctx.Logger()
}

// TradeLogger creates a specialized logger for trade events
func TradeLogger() zerolog.Logger {
	return Log.With().Str("component", "trading").Logger()
}

// WSLogger creates a specialized logger for WebSocket events
func WSLogger() zerolog.Logger {
	return Log.With().Str("component", "websocket").Logger()
}

// ExchangeLogger creates a specialized logger for exchange operations
func ExchangeLogger(exchange string) zerolog.Logger {
	return Log.With().
		Str("component", "exchange").
		Str("exchange", exchange).
		Logger()
}

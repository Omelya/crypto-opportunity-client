package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestInit_ConsoleOnly(t *testing.T) {
	cfg := Config{
		Level:   "info",
		Console: true,
		File:    false,
	}

	err := Init(cfg)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Logger should be initialized (just verify it doesn't panic)
	Log.Info().Msg("test")
}

func TestInit_FileOnly(t *testing.T) {
	tempDir := t.TempDir()
	logFile := filepath.Join(tempDir, "test.log")

	cfg := Config{
		Level:      "debug",
		Console:    false,
		File:       true,
		FilePath:   logFile,
		MaxSize:    10,
		MaxBackups: 2,
		MaxAge:     7,
		Compress:   false,
	}

	err := Init(cfg)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Write a log message
	Log.Info().Msg("test message")

	// Give it a moment to write
	time.Sleep(100 * time.Millisecond)

	// Verify file was created
	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		t.Error("Log file was not created")
	}
}

func TestInit_BothConsoleAndFile(t *testing.T) {
	tempDir := t.TempDir()
	logFile := filepath.Join(tempDir, "test.log")

	cfg := Config{
		Level:    "warn",
		Console:  true,
		File:     true,
		FilePath: logFile,
		MaxSize:  10,
	}

	err := Init(cfg)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Write logs
	Log.Warn().Msg("warning message")
	Log.Error().Msg("error message")

	time.Sleep(100 * time.Millisecond)

	// Verify file exists
	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		t.Error("Log file was not created")
	}
}

func TestInit_InvalidLevel(t *testing.T) {
	cfg := Config{
		Level:   "invalid",
		Console: true,
		File:    false,
	}

	err := Init(cfg)
	if err != nil {
		t.Fatalf("Init should not fail on invalid level: %v", err)
	}

	// Just verify it doesn't panic
	Log.Info().Msg("test with invalid level config")
}

func TestInit_CreateLogDirectory(t *testing.T) {
	tempDir := t.TempDir()
	logFile := filepath.Join(tempDir, "subdir", "nested", "test.log")

	cfg := Config{
		Level:    "info",
		Console:  false,
		File:     true,
		FilePath: logFile,
	}

	err := Init(cfg)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Write a message
	Log.Info().Msg("test")
	time.Sleep(100 * time.Millisecond)

	// Verify nested directory and file were created
	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		t.Error("Log file in nested directory was not created")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Level != "info" {
		t.Errorf("Expected level 'info', got '%s'", cfg.Level)
	}
	if !cfg.Console {
		t.Error("Expected console output enabled")
	}
	if !cfg.File {
		t.Error("Expected file output enabled")
	}
	if cfg.FilePath != "logs/app.log" {
		t.Errorf("Expected FilePath 'logs/app.log', got '%s'", cfg.FilePath)
	}
	if cfg.MaxSize != 100 {
		t.Errorf("Expected MaxSize 100, got %d", cfg.MaxSize)
	}
	if cfg.MaxBackups != 3 {
		t.Errorf("Expected MaxBackups 3, got %d", cfg.MaxBackups)
	}
	if cfg.MaxAge != 28 {
		t.Errorf("Expected MaxAge 28, got %d", cfg.MaxAge)
	}
	if !cfg.Compress {
		t.Error("Expected Compress true")
	}
}

func TestLogLevels(t *testing.T) {
	var buf bytes.Buffer

	// Create logger that writes to buffer
	testLogger := zerolog.New(&buf).With().Timestamp().Logger()
	Log = testLogger

	tests := []struct {
		name    string
		logFunc func(msg string) *zerolog.Event
		level   string
	}{
		{"Info", Info, "info"},
		{"Warn", Warn, "warn"},
		{"Error", Error, "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tt.logFunc("test message").Send()

			output := buf.String()
			if !strings.Contains(output, tt.level) {
				t.Errorf("Expected output to contain level '%s', got: %s", tt.level, output)
			}
			if !strings.Contains(output, "test message") {
				t.Errorf("Expected output to contain message, got: %s", output)
			}
		})
	}
}

func TestGetLogger(t *testing.T) {
	logger := GetLogger()
	if logger == nil {
		t.Error("Expected non-nil logger")
	}
}

func TestWithFields(t *testing.T) {
	var buf bytes.Buffer
	Log = zerolog.New(&buf).With().Timestamp().Logger()

	fields := map[string]interface{}{
		"user_id":  123,
		"exchange": "binance",
		"pair":     "BTCUSDT",
	}

	contextLogger := WithFields(fields)
	contextLogger.Info().Msg("test")

	output := buf.String()

	var logEntry map[string]interface{}
	if err := json.Unmarshal([]byte(output), &logEntry); err != nil {
		t.Fatalf("Failed to parse log output as JSON: %v", err)
	}

	// Verify all fields are present
	if logEntry["user_id"] != float64(123) {
		t.Errorf("Expected user_id=123, got %v", logEntry["user_id"])
	}
	if logEntry["exchange"] != "binance" {
		t.Errorf("Expected exchange=binance, got %v", logEntry["exchange"])
	}
	if logEntry["pair"] != "BTCUSDT" {
		t.Errorf("Expected pair=BTCUSDT, got %v", logEntry["pair"])
	}
}

func TestTradeLogger(t *testing.T) {
	var buf bytes.Buffer
	Log = zerolog.New(&buf).With().Timestamp().Logger()

	tradeLogger := TradeLogger()
	tradeLogger.Info().Msg("trade executed")

	output := buf.String()

	var logEntry map[string]interface{}
	if err := json.Unmarshal([]byte(output), &logEntry); err != nil {
		t.Fatalf("Failed to parse log output as JSON: %v", err)
	}

	if logEntry["component"] != "trading" {
		t.Errorf("Expected component=trading, got %v", logEntry["component"])
	}
}

func TestWSLogger(t *testing.T) {
	var buf bytes.Buffer
	Log = zerolog.New(&buf).With().Timestamp().Logger()

	wsLogger := WSLogger()
	wsLogger.Info().Msg("websocket connected")

	output := buf.String()

	var logEntry map[string]interface{}
	if err := json.Unmarshal([]byte(output), &logEntry); err != nil {
		t.Fatalf("Failed to parse log output as JSON: %v", err)
	}

	if logEntry["component"] != "websocket" {
		t.Errorf("Expected component=websocket, got %v", logEntry["component"])
	}
}

func TestExchangeLogger(t *testing.T) {
	var buf bytes.Buffer
	Log = zerolog.New(&buf).With().Timestamp().Logger()

	exchangeLogger := ExchangeLogger("binance")
	exchangeLogger.Info().Msg("order placed")

	output := buf.String()

	var logEntry map[string]interface{}
	if err := json.Unmarshal([]byte(output), &logEntry); err != nil {
		t.Fatalf("Failed to parse log output as JSON: %v", err)
	}

	if logEntry["component"] != "exchange" {
		t.Errorf("Expected component=exchange, got %v", logEntry["component"])
	}
	if logEntry["exchange"] != "binance" {
		t.Errorf("Expected exchange=binance, got %v", logEntry["exchange"])
	}
}

func TestInit_NeitherConsoleNorFile(t *testing.T) {
	cfg := Config{
		Level:   "info",
		Console: false,
		File:    false,
	}

	err := Init(cfg)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Should default to stdout
	// Just verify it doesn't panic
	Log.Info().Msg("test")
}

func TestLogRotation(t *testing.T) {
	tempDir := t.TempDir()
	logFile := filepath.Join(tempDir, "test.log")

	cfg := Config{
		Level:      "info",
		Console:    false,
		File:       true,
		FilePath:   logFile,
		MaxSize:    1, // 1KB - very small for testing
		MaxBackups: 2,
		MaxAge:     7,
		Compress:   false,
	}

	err := Init(cfg)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Write enough data to trigger rotation (>1KB)
	longMessage := strings.Repeat("x", 200)
	for i := 0; i < 10; i++ {
		Log.Info().Str("data", longMessage).Msgf("message %d", i)
	}

	time.Sleep(200 * time.Millisecond)

	// Check that log file exists
	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		t.Error("Log file was not created")
	}

	// Note: Testing actual rotation is tricky as lumberjack rotates asynchronously
	// This test mainly ensures the logger is configured for rotation
}

func TestJSONFormat(t *testing.T) {
	var buf bytes.Buffer

	// Create logger with JSON output
	testLogger := zerolog.New(&buf).With().Timestamp().Logger()
	Log = testLogger

	Log.Info().
		Str("field1", "value1").
		Int("field2", 42).
		Bool("field3", true).
		Msg("test message")

	output := buf.String()

	// Parse as JSON
	var logEntry map[string]interface{}
	if err := json.Unmarshal([]byte(output), &logEntry); err != nil {
		t.Fatalf("Log output is not valid JSON: %v\nOutput: %s", err, output)
	}

	// Verify fields
	if logEntry["level"] != "info" {
		t.Errorf("Expected level=info, got %v", logEntry["level"])
	}
	if logEntry["message"] != "test message" {
		t.Errorf("Expected message='test message', got %v", logEntry["message"])
	}
	if logEntry["field1"] != "value1" {
		t.Errorf("Expected field1='value1', got %v", logEntry["field1"])
	}
	if logEntry["field2"] != float64(42) {
		t.Errorf("Expected field2=42, got %v", logEntry["field2"])
	}
	if logEntry["field3"] != true {
		t.Errorf("Expected field3=true, got %v", logEntry["field3"])
	}
	if _, ok := logEntry["time"]; !ok {
		t.Error("Expected timestamp field")
	}
}

func TestMultipleInit(t *testing.T) {
	// Test that calling Init multiple times doesn't cause issues
	cfg := Config{
		Level:   "info",
		Console: true,
		File:    false,
	}

	err := Init(cfg)
	if err != nil {
		t.Fatalf("First Init failed: %v", err)
	}

	err = Init(cfg)
	if err != nil {
		t.Fatalf("Second Init failed: %v", err)
	}

	Log.Info().Msg("test after multiple init")
}

// Helper function to capture stderr
func captureStderr(f func()) string {
	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	f()

	w.Close()
	os.Stderr = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

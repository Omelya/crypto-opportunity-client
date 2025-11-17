package exchange

import (
	"errors"
	"testing"
	"time"
)

func TestWithRetry_Success(t *testing.T) {
	callCount := 0
	fn := func() (string, error) {
		callCount++
		return "success", nil
	}

	cfg := RetryConfig{
		MaxAttempts: 3,
		BaseDelay:   10 * time.Millisecond,
		MaxDelay:    100 * time.Millisecond,
	}

	result, err := WithRetry(fn, cfg)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result != "success" {
		t.Errorf("Expected 'success', got %s", result)
	}
	if callCount != 1 {
		t.Errorf("Expected 1 call, got %d", callCount)
	}
}

func TestWithRetry_SuccessAfterRetries(t *testing.T) {
	callCount := 0
	fn := func() (string, error) {
		callCount++
		if callCount < 3 {
			return "", errors.New("temporary error")
		}
		return "success", nil
	}

	cfg := RetryConfig{
		MaxAttempts: 3,
		BaseDelay:   10 * time.Millisecond,
		MaxDelay:    100 * time.Millisecond,
	}

	start := time.Now()
	result, err := WithRetry(fn, cfg)
	duration := time.Since(start)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result != "success" {
		t.Errorf("Expected 'success', got %s", result)
	}
	if callCount != 3 {
		t.Errorf("Expected 3 calls, got %d", callCount)
	}

	// Check that delays were applied (at least 10ms + 20ms = 30ms)
	expectedMinDelay := 30 * time.Millisecond
	if duration < expectedMinDelay {
		t.Errorf("Expected at least %v delay, got %v", expectedMinDelay, duration)
	}
}

func TestWithRetry_Failure(t *testing.T) {
	callCount := 0
	expectedErr := errors.New("permanent error")
	fn := func() (string, error) {
		callCount++
		return "", expectedErr
	}

	cfg := RetryConfig{
		MaxAttempts: 3,
		BaseDelay:   10 * time.Millisecond,
		MaxDelay:    100 * time.Millisecond,
	}

	result, err := WithRetry(fn, cfg)

	if err == nil {
		t.Error("Expected error, got nil")
	}
	if err != expectedErr {
		t.Errorf("Expected error %v, got %v", expectedErr, err)
	}
	if result != "" {
		t.Errorf("Expected empty result, got %s", result)
	}
	if callCount != 3 {
		t.Errorf("Expected 3 calls (max attempts), got %d", callCount)
	}
}

func TestWithRetry_ExponentialBackoff(t *testing.T) {
	var delays []time.Duration
	lastCall := time.Now()
	callCount := 0

	fn := func() (string, error) {
		now := time.Now()
		if callCount > 0 {
			delays = append(delays, now.Sub(lastCall))
		}
		lastCall = now
		callCount++
		return "", errors.New("error")
	}

	cfg := RetryConfig{
		MaxAttempts: 4,
		BaseDelay:   50 * time.Millisecond,
		MaxDelay:    500 * time.Millisecond,
	}

	WithRetry(fn, cfg)

	if len(delays) != 3 {
		t.Fatalf("Expected 3 delays, got %d", len(delays))
	}

	// First delay should be ~50ms (2^0 * 50ms)
	if delays[0] < 40*time.Millisecond || delays[0] > 70*time.Millisecond {
		t.Errorf("First delay should be ~50ms, got %v", delays[0])
	}

	// Second delay should be ~100ms (2^1 * 50ms)
	if delays[1] < 90*time.Millisecond || delays[1] > 120*time.Millisecond {
		t.Errorf("Second delay should be ~100ms, got %v", delays[1])
	}

	// Third delay should be ~200ms (2^2 * 50ms)
	if delays[2] < 180*time.Millisecond || delays[2] > 230*time.Millisecond {
		t.Errorf("Third delay should be ~200ms, got %v", delays[2])
	}
}

func TestWithRetry_MaxDelay(t *testing.T) {
	var delays []time.Duration
	lastCall := time.Now()
	callCount := 0

	fn := func() (string, error) {
		now := time.Now()
		if callCount > 0 {
			delays = append(delays, now.Sub(lastCall))
		}
		lastCall = now
		callCount++
		return "", errors.New("error")
	}

	cfg := RetryConfig{
		MaxAttempts: 5,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    150 * time.Millisecond, // Cap at 150ms
	}

	WithRetry(fn, cfg)

	// After a few retries, delay should be capped at MaxDelay
	for i, delay := range delays {
		if i >= 1 && delay > 160*time.Millisecond {
			t.Errorf("Delay %d should be capped at ~150ms, got %v", i, delay)
		}
	}
}

func TestDefaultRetryConfig(t *testing.T) {
	cfg := DefaultRetryConfig()

	if cfg.MaxAttempts != 3 {
		t.Errorf("Expected MaxAttempts=3, got %d", cfg.MaxAttempts)
	}
	if cfg.BaseDelay != 1*time.Second {
		t.Errorf("Expected BaseDelay=1s, got %v", cfg.BaseDelay)
	}
	if cfg.MaxDelay != 10*time.Second {
		t.Errorf("Expected MaxDelay=10s, got %v", cfg.MaxDelay)
	}
}

func TestWithRetry_DifferentTypes(t *testing.T) {
	// Test with int
	intFn := func() (int, error) {
		return 42, nil
	}
	intResult, err := WithRetry(intFn, DefaultRetryConfig())
	if err != nil || intResult != 42 {
		t.Errorf("Int retry failed: result=%d, err=%v", intResult, err)
	}

	// Test with struct
	type TestStruct struct {
		Value string
	}
	structFn := func() (TestStruct, error) {
		return TestStruct{Value: "test"}, nil
	}
	structResult, err := WithRetry(structFn, DefaultRetryConfig())
	if err != nil || structResult.Value != "test" {
		t.Errorf("Struct retry failed: result=%v, err=%v", structResult, err)
	}

	// Test with pointer
	ptrFn := func() (*TestStruct, error) {
		return &TestStruct{Value: "test"}, nil
	}
	ptrResult, err := WithRetry(ptrFn, DefaultRetryConfig())
	if err != nil || ptrResult == nil || ptrResult.Value != "test" {
		t.Errorf("Pointer retry failed: result=%v, err=%v", ptrResult, err)
	}
}

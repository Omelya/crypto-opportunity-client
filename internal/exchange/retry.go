package exchange

import (
	"log"
	"math"
	"time"
)

// RetryConfig defines retry behavior configuration
type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

// DefaultRetryConfig returns sensible defaults for API retries
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts: 3,
		BaseDelay:   1 * time.Second,
		MaxDelay:    10 * time.Second,
	}
}

// WithRetry executes a function with exponential backoff retry logic
// Returns the result and error from the last attempt
func WithRetry[T any](fn func() (T, error), cfg RetryConfig) (T, error) {
	var result T
	var err error

	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		result, err = fn()
		if err == nil {
			return result, nil
		}

		// If this was the last attempt, return the error
		if attempt >= cfg.MaxAttempts {
			break
		}

		// Calculate exponential backoff delay
		delay := time.Duration(float64(cfg.BaseDelay) * math.Pow(2, float64(attempt-1)))
		if delay > cfg.MaxDelay {
			delay = cfg.MaxDelay
		}

		log.Printf("⚠️  API call attempt %d/%d failed: %v. Retrying in %v...",
			attempt, cfg.MaxAttempts, err, delay)
		time.Sleep(delay)
	}

	return result, err
}

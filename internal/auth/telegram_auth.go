package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Omelya/crypto_opportunity_client/internal/models"
)

var (
	ErrAuthFailed    = errors.New("authentication failed")
	ErrInvalidResponse = errors.New("invalid response from server")
)

// TelegramAuth handles Telegram-based authentication
type TelegramAuth struct {
	serverURL  string
	httpClient *http.Client
}

// NewTelegramAuth creates a new Telegram auth handler
func NewTelegramAuth(serverURL string) *TelegramAuth {
	return &TelegramAuth{
		serverURL: serverURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// InitAuthRequest represents the init auth request
type InitAuthRequest struct {
	TelegramID int64 `json:"telegram_id"`
}

// InitAuthResponse represents the init auth response
type InitAuthResponse struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
	Message   string    `json:"message"`
}

// VerifyAuthRequest represents the verify auth request
type VerifyAuthRequest struct {
	TelegramID int64  `json:"telegram_id"`
	Code       string `json:"code"`
}

// InitAuth initiates Telegram authentication
func (t *TelegramAuth) InitAuth(telegramID int64) (*InitAuthResponse, error) {
	reqBody := InitAuthRequest{
		TelegramID: telegramID,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/client/auth/telegram-init", t.serverURL)
	resp, err := t.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to server: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned error: %s", string(body))
	}

	var initResp InitAuthResponse
	if err := json.Unmarshal(body, &initResp); err != nil {
		return nil, ErrInvalidResponse
	}

	return &initResp, nil
}

// VerifyAuth verifies Telegram authentication with code
func (t *TelegramAuth) VerifyAuth(telegramID int64, code string) (*models.AuthResponse, error) {
	reqBody := VerifyAuthRequest{
		TelegramID: telegramID,
		Code:       code,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/client/auth/telegram-verify", t.serverURL)
	resp, err := t.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to server: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("authentication failed: %s", string(body))
	}

	var authResp models.AuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return nil, ErrInvalidResponse
	}

	return &authResp, nil
}

// RefreshToken refreshes an expired token
func (t *TelegramAuth) RefreshToken(oldToken string) (*models.AuthResponse, error) {
	reqBody := map[string]string{
		"token": oldToken,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/client/auth/refresh", t.serverURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", oldToken))

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token refresh failed: %s", string(body))
	}

	var authResp models.AuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return nil, ErrInvalidResponse
	}

	return &authResp, nil
}

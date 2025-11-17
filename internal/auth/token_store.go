package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/99designs/keyring"
)

var (
	ErrTokenNotFound = errors.New("token not found")
	ErrInvalidToken  = errors.New("invalid token")
)

// TokenStore manages secure storage of authentication tokens
type TokenStore interface {
	SaveToken(token string, expiresAt time.Time) error
	GetToken() (string, error)
	DeleteToken() error
	IsTokenValid() bool
}

// KeyringTokenStore uses OS keyring for secure token storage
type KeyringTokenStore struct {
	ring        keyring.Keyring
	serviceName string
	accountName string
}

// NewKeyringTokenStore creates a new keyring-based token store
func NewKeyringTokenStore(serviceName, accountName string) (*KeyringTokenStore, error) {
	ring, err := keyring.Open(keyring.Config{
		ServiceName:              serviceName,
		AllowedBackends:          []keyring.BackendType{
			keyring.KeyCtlBackend,
			keyring.SecretServiceBackend,
			keyring.KWalletBackend,
			keyring.WinCredBackend,
			keyring.KeychainBackend,
			keyring.FileBackend,
		},
		KeychainTrustApplication: true,
		FileDir:                  getConfigDir(),
		FilePasswordFunc:         fileKeyringPassword,
	})
	if err != nil {
		return nil, err
	}

	return &KeyringTokenStore{
		ring:        ring,
		serviceName: serviceName,
		accountName: accountName,
	}, nil
}

type tokenData struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (k *KeyringTokenStore) SaveToken(token string, expiresAt time.Time) error {
	data := tokenData{
		Token:     token,
		ExpiresAt: expiresAt,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return k.ring.Set(keyring.Item{
		Key:  k.accountName,
		Data: jsonData,
	})
}

func (k *KeyringTokenStore) GetToken() (string, error) {
	item, err := k.ring.Get(k.accountName)
	if err != nil {
		if err == keyring.ErrKeyNotFound {
			return "", ErrTokenNotFound
		}
		return "", err
	}

	var data tokenData
	if err := json.Unmarshal(item.Data, &data); err != nil {
		return "", ErrInvalidToken
	}

	// Check if token is expired
	if time.Now().After(data.ExpiresAt) {
		return "", ErrInvalidToken
	}

	return data.Token, nil
}

func (k *KeyringTokenStore) DeleteToken() error {
	return k.ring.Remove(k.accountName)
}

func (k *KeyringTokenStore) IsTokenValid() bool {
	_, err := k.GetToken()
	return err == nil
}

func getConfigDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ".crypto-client"
	}
	return filepath.Join(homeDir, ".crypto-client")
}

func fileKeyringPassword(prompt string) (string, error) {
	// For file backend, use a default password
	// In production, this should be user-provided
	return "crypto-client-default-password", nil
}

// FileTokenStore is a simple file-based token store (fallback)
type FileTokenStore struct {
	filepath string
}

// NewFileTokenStore creates a new file-based token store
func NewFileTokenStore(filepath string) *FileTokenStore {
	return &FileTokenStore{filepath: filepath}
}

func (f *FileTokenStore) SaveToken(token string, expiresAt time.Time) error {
	data := tokenData{
		Token:     token,
		ExpiresAt: expiresAt,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(f.filepath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	return os.WriteFile(f.filepath, jsonData, 0600)
}

func (f *FileTokenStore) GetToken() (string, error) {
	data, err := os.ReadFile(f.filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrTokenNotFound
		}
		return "", err
	}

	var tokenInfo tokenData
	if err := json.Unmarshal(data, &tokenInfo); err != nil {
		return "", ErrInvalidToken
	}

	// Check if token is expired
	if time.Now().After(tokenInfo.ExpiresAt) {
		return "", ErrInvalidToken
	}

	return tokenInfo.Token, nil
}

func (f *FileTokenStore) DeleteToken() error {
	return os.Remove(f.filepath)
}

func (f *FileTokenStore) IsTokenValid() bool {
	_, err := f.GetToken()
	return err == nil
}

package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/99designs/keyring"
)

var (
	ErrExchangeNotFound = errors.New("exchange not found")
	ErrInvalidKey       = errors.New("invalid encryption key")
)

// ExchangeCredentials represents API credentials for an exchange
type ExchangeCredentials struct {
	Exchange   string    `json:"exchange"`
	APIKey     string    `json:"api_key"`
	SecretKey  string    `json:"secret_key"`
	Passphrase string    `json:"passphrase,omitempty"` // For OKX
	CreatedAt  time.Time `json:"created_at"`
	IsValid    bool      `json:"is_valid"`
}

// KeyManager manages encrypted exchange API keys
type KeyManager struct {
	ring        keyring.Keyring
	serviceName string
}

// NewKeyManager creates a new key manager
func NewKeyManager(serviceName string) (*KeyManager, error) {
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
		FileDir:                  getDefaultConfigDir(),
		FilePasswordFunc:         fileKeyringPassword,
	})
	if err != nil {
		return nil, err
	}

	return &KeyManager{
		ring:        ring,
		serviceName: serviceName,
	}, nil
}

// AddExchange adds exchange credentials
func (km *KeyManager) AddExchange(exchange, apiKey, secretKey, passphrase string) error {
	creds := ExchangeCredentials{
		Exchange:   exchange,
		APIKey:     apiKey,
		SecretKey:  secretKey,
		Passphrase: passphrase,
		CreatedAt:  time.Now(),
		IsValid:    false, // Will be validated separately
	}

	jsonData, err := json.Marshal(creds)
	if err != nil {
		return err
	}

	keyName := fmt.Sprintf("exchange_%s", exchange)
	return km.ring.Set(keyring.Item{
		Key:  keyName,
		Data: jsonData,
	})
}

// GetCredentials retrieves exchange credentials
func (km *KeyManager) GetCredentials(exchange string) (*ExchangeCredentials, error) {
	keyName := fmt.Sprintf("exchange_%s", exchange)
	item, err := km.ring.Get(keyName)
	if err != nil {
		if err == keyring.ErrKeyNotFound {
			return nil, ErrExchangeNotFound
		}
		return nil, err
	}

	var creds ExchangeCredentials
	if err := json.Unmarshal(item.Data, &creds); err != nil {
		return nil, err
	}

	return &creds, nil
}

// RemoveExchange removes exchange credentials
func (km *KeyManager) RemoveExchange(exchange string) error {
	keyName := fmt.Sprintf("exchange_%s", exchange)
	return km.ring.Remove(keyName)
}

// ListExchanges lists all configured exchanges
func (km *KeyManager) ListExchanges() ([]string, error) {
	keys, err := km.ring.Keys()
	if err != nil {
		return nil, err
	}

	exchanges := make([]string, 0)
	for _, key := range keys {
		if len(key) > 9 && key[:9] == "exchange_" {
			exchanges = append(exchanges, key[9:])
		}
	}

	return exchanges, nil
}

// UpdateValidation updates validation status for exchange
func (km *KeyManager) UpdateValidation(exchange string, isValid bool) error {
	creds, err := km.GetCredentials(exchange)
	if err != nil {
		return err
	}

	creds.IsValid = isValid

	jsonData, err := json.Marshal(creds)
	if err != nil {
		return err
	}

	keyName := fmt.Sprintf("exchange_%s", exchange)
	return km.ring.Set(keyring.Item{
		Key:  keyName,
		Data: jsonData,
	})
}

func fileKeyringPassword(prompt string) (string, error) {
	return "crypto-client-keys", nil
}

// FileKeyManager is a file-based key manager with encryption (fallback)
type FileKeyManager struct {
	filepath      string
	encryptionKey []byte
}

// NewFileKeyManager creates a new file-based key manager
func NewFileKeyManager(filepath string, password string) (*FileKeyManager, error) {
	// Derive encryption key from password
	key := make([]byte, 32)
	copy(key, []byte(password))

	return &FileKeyManager{
		filepath:      filepath,
		encryptionKey: key,
	}, nil
}

type fileCredentialsStore struct {
	Exchanges map[string]ExchangeCredentials `json:"exchanges"`
}

// AddExchange adds exchange credentials (encrypted)
func (fkm *FileKeyManager) AddExchange(exchange, apiKey, secretKey, passphrase string) error {
	store, err := fkm.loadStore()
	if err != nil {
		store = &fileCredentialsStore{
			Exchanges: make(map[string]ExchangeCredentials),
		}
	}

	store.Exchanges[exchange] = ExchangeCredentials{
		Exchange:   exchange,
		APIKey:     apiKey,
		SecretKey:  secretKey,
		Passphrase: passphrase,
		CreatedAt:  time.Now(),
		IsValid:    false,
	}

	return fkm.saveStore(store)
}

// GetCredentials retrieves exchange credentials
func (fkm *FileKeyManager) GetCredentials(exchange string) (*ExchangeCredentials, error) {
	store, err := fkm.loadStore()
	if err != nil {
		return nil, err
	}

	creds, exists := store.Exchanges[exchange]
	if !exists {
		return nil, ErrExchangeNotFound
	}

	return &creds, nil
}

// RemoveExchange removes exchange credentials
func (fkm *FileKeyManager) RemoveExchange(exchange string) error {
	store, err := fkm.loadStore()
	if err != nil {
		return err
	}

	delete(store.Exchanges, exchange)
	return fkm.saveStore(store)
}

// ListExchanges lists all configured exchanges
func (fkm *FileKeyManager) ListExchanges() ([]string, error) {
	store, err := fkm.loadStore()
	if err != nil {
		return nil, err
	}

	exchanges := make([]string, 0, len(store.Exchanges))
	for exchange := range store.Exchanges {
		exchanges = append(exchanges, exchange)
	}

	return exchanges, nil
}

// loadStore loads and decrypts credentials store
func (fkm *FileKeyManager) loadStore() (*fileCredentialsStore, error) {
	encryptedData, err := os.ReadFile(fkm.filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return &fileCredentialsStore{
				Exchanges: make(map[string]ExchangeCredentials),
			}, nil
		}
		return nil, err
	}

	decryptedData, err := fkm.decrypt(encryptedData)
	if err != nil {
		return nil, err
	}

	var store fileCredentialsStore
	if err := json.Unmarshal(decryptedData, &store); err != nil {
		return nil, err
	}

	return &store, nil
}

// saveStore encrypts and saves credentials store
func (fkm *FileKeyManager) saveStore(store *fileCredentialsStore) error {
	jsonData, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}

	encryptedData, err := fkm.encrypt(jsonData)
	if err != nil {
		return err
	}

	dir := filepath.Dir(fkm.filepath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	return os.WriteFile(fkm.filepath, encryptedData, 0600)
}

// encrypt encrypts data using AES-256-GCM
func (fkm *FileKeyManager) encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(fkm.encryptionKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// decrypt decrypts data using AES-256-GCM
func (fkm *FileKeyManager) decrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(fkm.encryptionKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, ErrInvalidKey
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrInvalidKey
	}

	return plaintext, nil
}

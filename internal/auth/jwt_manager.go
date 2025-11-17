package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrTokenExpired = errors.New("token expired")
	ErrInvalidClaims = errors.New("invalid token claims")
)

// Claims represents JWT claims
type Claims struct {
	UserID    uint   `json:"user_id"`
	SessionID string `json:"session_id"`
	jwt.RegisteredClaims
}

// JWTManager manages JWT tokens
type JWTManager struct {
	tokenStore TokenStore
	secretKey  string
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(tokenStore TokenStore, secretKey string) *JWTManager {
	return &JWTManager{
		tokenStore: tokenStore,
		secretKey:  secretKey,
	}
}

// SaveToken saves a JWT token to secure storage
func (j *JWTManager) SaveToken(tokenString string) error {
	claims, err := j.ParseToken(tokenString)
	if err != nil {
		return err
	}

	expiresAt := claims.ExpiresAt.Time
	return j.tokenStore.SaveToken(tokenString, expiresAt)
}

// GetToken retrieves the current valid token
func (j *JWTManager) GetToken() (string, error) {
	return j.tokenStore.GetToken()
}

// DeleteToken removes the stored token
func (j *JWTManager) DeleteToken() error {
	return j.tokenStore.DeleteToken()
}

// IsTokenValid checks if the stored token is valid
func (j *JWTManager) IsTokenValid() bool {
	token, err := j.tokenStore.GetToken()
	if err != nil {
		return false
	}

	_, err = j.ParseToken(token)
	return err == nil
}

// ParseToken parses and validates a JWT token
func (j *JWTManager) ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(j.secretKey), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// Check expiration
		if claims.ExpiresAt.Time.Before(time.Now()) {
			return nil, ErrTokenExpired
		}
		return claims, nil
	}

	return nil, ErrInvalidClaims
}

// GetUserID returns the user ID from the stored token
func (j *JWTManager) GetUserID() (uint, error) {
	token, err := j.tokenStore.GetToken()
	if err != nil {
		return 0, err
	}

	claims, err := j.ParseToken(token)
	if err != nil {
		return 0, err
	}

	return claims.UserID, nil
}

// GetSessionID returns the session ID from the stored token
func (j *JWTManager) GetSessionID() (string, error) {
	token, err := j.tokenStore.GetToken()
	if err != nil {
		return "", err
	}

	claims, err := j.ParseToken(token)
	if err != nil {
		return "", err
	}

	return claims.SessionID, nil
}

// CreateToken creates a new JWT token (for testing purposes)
func CreateToken(userID uint, sessionID string, secretKey string, duration time.Duration) (string, error) {
	claims := &Claims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

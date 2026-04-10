package utils

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/o1egl/paseto"
	"golang.org/x/crypto/chacha20poly1305"
)

var (
	// ErrExpiredToken is returned when a token has passed its expiration time.
	ErrExpiredToken = fmt.Errorf("token has expired")
	// ErrInvalidToken is returned when a token cannot be decrypted or validated.
	ErrInvalidToken = fmt.Errorf("token is invalid")
	// ErrInvalidTokenSecret is returned when the secret key length is incorrect.
	ErrInvalidTokenSecret = fmt.Errorf("invalid secret; must have %d characters", chacha20poly1305.KeySize)
)

// TokenPayload represents the data stored in a PASETO token.
type TokenPayload struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// NewTokenPayload creates a new token payload with a unique ID and expiration time.
func NewTokenPayload(email string, duration time.Duration) (payload *TokenPayload, err error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return
	}

	payload = &TokenPayload{
		ID:        id,
		Email:     email,
		IssuedAt:  time.Now(),
		ExpiresAt: time.Now().Add(duration),
	}

	return
}

// Valid checks if the token payload has expired.
func (t *TokenPayload) Valid() error {
	if time.Now().After(t.ExpiresAt) {
		return ErrExpiredToken
	}
	return nil
}

// TokenMaker handles creation and validation of PASETO tokens.
type TokenMaker struct {
	secretKey []byte
	engine    *paseto.V2
}

// NewTokenMaker creates a new TokenMaker with the specified secret key.
// The secret must be exactly 32 characters for ChaCha20-Poly1305 encryption.
func NewTokenMaker(secret string) (maker *TokenMaker, err error) {
	if len(secret) != chacha20poly1305.KeySize {
		err = ErrInvalidTokenSecret
		return
	}

	maker = &TokenMaker{
		secretKey: []byte(secret),
		engine:    paseto.NewV2(),
	}
	return
}

// Create generates a new encrypted PASETO token for the specified email and duration.
func (t *TokenMaker) Create(email string, duration time.Duration) (token string, err error) {
	payload, err := NewTokenPayload(email, duration)
	if err != nil {
		return
	}

	return t.engine.Encrypt(t.secretKey, payload, nil)
}

// Validate decrypts and validates a PASETO token, returning the payload on success.
func (t *TokenMaker) Validate(token string) (payload *TokenPayload, err error) {
	payload = &TokenPayload{}
	err = t.engine.Decrypt(token, t.secretKey, payload, nil)
	if err != nil {
		return nil, ErrInvalidToken
	}

	err = payload.Valid()
	return
}

package main

import (
    "crypto/rand"
    "encoding/hex"
    "sync"
)

// AuthManager хранит соответствие токен → имя пользователя
type AuthManager struct {
    mu       sync.RWMutex
    tokens   map[string]string // token -> username
}

func NewAuthManager() *AuthManager {
    return &AuthManager{
        tokens: make(map[string]string),
    }
}

// GenerateToken создаёт случайный токен (32 байта в hex = 64 символа)
func GenerateToken() (string, error) {
    b := make([]byte, 32)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}

// Register регистрирует пользователя и возвращает токен
func (a *AuthManager) Register(username string) (string, error) {
    token, err := GenerateToken()
    if err != nil {
        return "", err
    }
    
    a.mu.Lock()
    a.tokens[token] = username
    a.mu.Unlock()
    
    return token, nil
}

// GetUsername возвращает имя пользователя по токену
func (a *AuthManager) GetUsername(token string) (string, bool) {
    a.mu.RLock()
    defer a.mu.RUnlock()
    
    username, ok := a.tokens[token]
    return username, ok
}
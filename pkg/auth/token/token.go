package token

import (
	"base-project/pkg/env"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Token interface {
	GenerateToken(id uuid.UUID, roleID int64) (string, error)
	ValidateToken(tokenString string) (*jwt.Token, error)
	ExtractClaims(tokenString string) (jwt.MapClaims, error)
}

type TokenImpl struct {
	env *env.Env
}

func NewToken(cfg *env.Env) Token {
	return &TokenImpl{
		env: cfg,
	}
}

func (t *TokenImpl) GenerateToken(id uuid.UUID, roleID int64) (string, error) {
	claims := jwt.MapClaims{
		"iss":  "go-ecommerce",
		"sub":  id,
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
		"role": roleID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(t.env.Secret.JwtSecretKey))
}

func (t *TokenImpl) ValidateToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(t.env.Secret.JwtSecretKey), nil
	})
}

func (t *TokenImpl) ExtractClaims(tokenString string) (jwt.MapClaims, error) {
	token, err := t.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token claims")
}

package jwt

import (
	"errors"
	"fmt"
	"grpc_auth/internal/core/apperrors"
	"grpc_auth/internal/domain/types"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	accessTokenType = "access"

	minSecretLen = 5
)

type Config struct {
	AccessSecret   string        `env:"ACCESS_SECRET"`
	AccessDuration time.Duration `yaml:"access_duration"`
}

type JwtProvider struct {
	accessSecret   string
	accessDuration time.Duration
}

func NewJwtProvider(c Config) (*JwtProvider, error) {
	if len(c.AccessSecret) < minSecretLen {
		return nil, fmt.Errorf("access secret must be at least %d bytes: %w", minSecretLen, apperrors.ErrInvalid)
	}

	if c.AccessDuration <= 0 {
		return nil, fmt.Errorf("token durations must be positive: %w", apperrors.ErrInvalid)
	}

	return &JwtProvider{
		accessSecret:   c.AccessSecret,
		accessDuration: c.AccessDuration,
	}, nil
}

func (j JwtProvider) GenAccessToken(userId uuid.UUID, role string) (string, error) {
	return jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		NewTokenClaims(userId, accessTokenType, role, j.accessDuration),
	).
		SignedString([]byte(j.accessSecret))
}

func (j JwtProvider) ValidateAccess(access string) error {
	claims, err := parseToken(access, []byte(j.accessSecret), accessTokenType)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return fmt.Errorf("token is %w", apperrors.ErrExpired)
		}

		return fmt.Errorf("%w token", apperrors.ErrInvalid)
	}

	if claims.ExpiresAt == nil || claims.IssuedAt == nil {
		return fmt.Errorf("%w token", apperrors.ErrInvalid)
	}

	if _, err := types.NewRole(claims.Role); err != nil {
		return fmt.Errorf("role is %w", apperrors.ErrInvalid)
	}

	return nil
}

func (j JwtProvider) GetIdFromAccessToken(access string) (uuid.UUID, error) {
	claims, err := parseToken(access, []byte(j.accessSecret), accessTokenType)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w token", apperrors.ErrInvalid)
	}

	id, err := uuid.Parse(claims.UserId)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w user id in token", apperrors.ErrInvalid)
	}

	return id, nil
}

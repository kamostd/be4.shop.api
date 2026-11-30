package hashers

import (
	"fmt"
	"grpc_auth/internal/core/apperrors"
	"grpc_auth/internal/core/hashers/mapper"

	"golang.org/x/crypto/bcrypt"
)

type Config struct {
	Cost   int    `yaml:"cost"`
	Pepper string `env:"BCRYPT_PEPPER"`
}

type PasswordHasher struct {
	cost   int
	pepper string
}

func NewHasher(c Config) (*PasswordHasher, error) {
	if c.Cost <= 0 {
		return nil, fmt.Errorf("cost from hasher config is %w", apperrors.ErrInvalid)
	}

	if len(c.Pepper) <= 0 {
		return nil, fmt.Errorf("pepper from hasher config is %w", apperrors.ErrInvalid)
	}

	return &PasswordHasher{
		cost:   c.Cost,
		pepper: c.Pepper,
	}, nil
}

func (p PasswordHasher) PasswordHashing(password string) ([]byte, error) {
	pepperedPassword := password + p.pepper

	if len([]byte(pepperedPassword)) > 72 {
		return nil, fmt.Errorf("password %w", apperrors.ErrTooLong)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(pepperedPassword), p.cost)
	if err != nil {
		return nil, mapper.FromBcryptHash(err)
	}

	return passwordHash, nil
}

func (p PasswordHasher) CompareHashAndPassword(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password+p.pepper)); err != nil {
		return mapper.FromBcryptCompare(err)

	}

	return nil
}

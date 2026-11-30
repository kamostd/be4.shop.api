package helpers

import (
	"crypto/rand"
	"fmt"
	"grpc_auth/internal/core/apperrors"
	"math/big"
)

func RandChar(alphabet string) (byte, error) {
	i, err := RandInt(len(alphabet))
	if err != nil {
		return 0, err
	}
	return alphabet[i], nil
}

func RandInt(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, fmt.Errorf("password: random: %w", apperrors.ErrInternal)
	}
	return int(n.Int64()), nil
}

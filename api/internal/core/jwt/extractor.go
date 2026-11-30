package jwt

import (
	"fmt"
	"shop_api/internal/core/apperrors"

	"github.com/golang-jwt/jwt/v5"
)

const roleKey = "role"

type JwtExtractor struct{}

func (j JwtExtractor) ExtractRoleUnverified(tokenString string) (string, error) {
	claims := jwt.MapClaims{}

	_, _, err := jwt.NewParser().ParseUnverified(tokenString, claims)
	if err != nil {
		return "", MapJWT(err)
	}

	role, ok := claims[roleKey].(string)
	if !ok || role == "" {
		return "", fmt.Errorf("%w: role claim", apperrors.ErrInvalid)
	}
	return role, nil
}

package jwt

import (
	"errors"
	"fmt"
	"shop_api/internal/core/apperrors"

	"github.com/golang-jwt/jwt/v5"
)

func MapJWT(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return apperrors.ErrExpired

	case errors.Is(err, jwt.ErrTokenMalformed),
		errors.Is(err, jwt.ErrTokenUnverifiable),
		errors.Is(err, jwt.ErrTokenRequiredClaimMissing):
		return fmt.Errorf("%w: token", apperrors.ErrInvalid)

	case errors.Is(err, jwt.ErrTokenSignatureInvalid),
		errors.Is(err, jwt.ErrTokenNotValidYet),
		errors.Is(err, jwt.ErrTokenUsedBeforeIssued),
		errors.Is(err, jwt.ErrTokenInvalidClaims):
		return apperrors.ErrUnauthorized

	default:
		return apperrors.ErrUnauthorized
	}
}

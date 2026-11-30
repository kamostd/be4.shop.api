package utils

import (
	"fmt"
	"shop_api/internal/core/apperrors"
	"strings"
	"unicode/utf8"
)

func ValidateString(field, value string, maxLen int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%s: %w", field, apperrors.ErrEmpty)
	}
	if utf8.RuneCountInString(value) > maxLen {
		return "", fmt.Errorf("%s: %w (max %d)", field, apperrors.ErrTooLong, maxLen)
	}
	return value, nil
}

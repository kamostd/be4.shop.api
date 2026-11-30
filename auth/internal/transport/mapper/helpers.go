package mapper

import (
	"grpc_auth/internal/core/apperrors"
	"strings"
)

func ruleToErr(ruleID string) error {
	switch {
	case ruleID == "required",
		strings.HasSuffix(ruleID, ".min_len"):
		return apperrors.ErrEmpty

	case strings.HasSuffix(ruleID, ".max_bytes"):
		return apperrors.ErrTooLong

	case strings.HasSuffix(ruleID, ".defined_only"):
		return apperrors.ErrType

	case strings.HasSuffix(ruleID, ".pattern"),
		strings.HasSuffix(ruleID, ".email"):
		return apperrors.ErrSyntax

	default:
		return apperrors.ErrInvalidInput
	}
}

package statuscode

import (
	"errors"
	"net/http"
	"shop_api/internal/core/apperrors"
)

func Map(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, apperrors.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, apperrors.ErrConflict), errors.Is(err, apperrors.ErrAlreadyExists):
		return http.StatusConflict
	case errors.Is(err, apperrors.ErrTooLong):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, apperrors.ErrEmpty),
		errors.Is(err, apperrors.ErrInvalid),
		errors.Is(err, apperrors.ErrInvalidInput),
		errors.Is(err, apperrors.ErrType),
		errors.Is(err, apperrors.ErrSyntax):
		return http.StatusBadRequest
	case errors.Is(err, apperrors.ErrInternal):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

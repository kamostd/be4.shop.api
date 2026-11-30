package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"shop_api/internal/core/apperrors"
	"strconv"
)

func WriteJson(w http.ResponseWriter, message any, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(message)
}

func WriteImage(w http.ResponseWriter, message []byte, statusCode int) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment")

	w.WriteHeader(statusCode)
	w.Write(message)
}

func ParseJsonError(err error) error {
	if syntaxErr, ok := errors.AsType[*json.SyntaxError](err); ok {
		return fmt.Errorf("%w: %s", apperrors.ErrSyntax, syntaxErr.Error())
	} else if typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		return fmt.Errorf(
			"%w: JSON-Type: %s\nExpected-Type: %s\nJSON-Field: %s",
			apperrors.ErrType,
			typeErr.Value,
			typeErr.Type.Name(),
			typeErr.Field,
		)
	} else if errors.Is(err, io.EOF) {
		return fmt.Errorf("%w %s", apperrors.ErrEmpty, "request")

	}

	return apperrors.ErrInternal
}

func ParseOptionalPositivInt(r *http.Request, paramKey string) (*int, error) {
	param := r.URL.Query()[paramKey]

	if len(param) > 1 {
		return nil, apperrors.ErrTooMuch
	}

	if len(param) == 0 {
		return nil, nil
	}

	convParam, err := strconv.Atoi(param[0])
	if err != nil {
		return nil, err
	}

	if convParam < 0 {
		return nil, apperrors.ErrInvalid
	}

	return &convParam, nil
}

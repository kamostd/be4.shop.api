package mapper

import (
	"context"
	apiv1 "contracts_proto/go"
	"errors"
	"fmt"
	"net/http"
	"shop_api/internal/core/apperrors"
	"shop_api/internal/domain"
	"shop_api/internal/transport/view"

	"github.com/go-playground/validator/v10"
)

func ToRegistrationUser(req view.RegistrationRequest) (domain.RegistrationUser, error) {
	return domain.NewRegistrationUser(
		req.Name,
		req.Surname,
		req.Phone,
		req.Email,
		req.Login,
		req.Password,
	)
}

func ToAuthenticationUser(req view.AuthenticationRequest) (domain.AuthenticationUser, error) {
	return domain.NewAuthenticationUser(
		req.Login,
		req.Password,
	)

}

func ValidationErrorMap(err error) error {
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors
	if !errors.As(err, &ve) || len(ve) == 0 {
		return apperrors.ErrInternal
	}

	fe := ve[0]

	switch fe.Tag() {
	case "required":
		return fmt.Errorf("%w: %s", apperrors.ErrEmpty, fe.Field())
	case "max":
		return fmt.Errorf("%w: %s", apperrors.ErrTooLong, fe.Field())
	case "email":
		return fmt.Errorf("%w: %s", apperrors.ErrSyntax, fe.Field())
	default:
		return fmt.Errorf("%w: %s", apperrors.ErrInvalidInput, fe.Field())
	}
}

func ToTokensRequest(token string) *apiv1.TokenRequest {
	return &apiv1.TokenRequest{
		Token: token,
	}
}

func ErrorToStatuscode(err error) int {
	switch {
	case err == nil:
		return http.StatusOK

	// 401: не аутентифицирован / токен просрочен
	case errors.Is(err, apperrors.ErrUnauthorized),
		errors.Is(err, apperrors.ErrExpired):
		return http.StatusUnauthorized

	// 403: аутентифицирован, но нет прав
	case errors.Is(err, apperrors.ErrForbidden):
		return http.StatusForbidden

	// 404
	case errors.Is(err, apperrors.ErrNotFound):
		return http.StatusNotFound

	// 409: дубликаты и конфликты состояния
	case errors.Is(err, apperrors.ErrAlreadyExists),
		errors.Is(err, apperrors.ErrConflict):
		return http.StatusConflict

	// 413: слишком большой объём данных
	case errors.Is(err, apperrors.ErrTooMuch):
		return http.StatusRequestEntityTooLarge

	// 400: ошибки ввода
	case errors.Is(err, apperrors.ErrEmpty),
		errors.Is(err, apperrors.ErrTooLong),
		errors.Is(err, apperrors.ErrInvalid),
		errors.Is(err, apperrors.ErrInvalidInput),
		errors.Is(err, apperrors.ErrType),
		errors.Is(err, apperrors.ErrSyntax):
		return http.StatusBadRequest

	// контекст
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusGatewayTimeout
	case errors.Is(err, context.Canceled):
		return 499

	// 500: ErrInternal и всё неизвестное
	case errors.Is(err, apperrors.ErrInternal):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

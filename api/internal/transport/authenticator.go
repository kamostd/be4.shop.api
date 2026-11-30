package transport

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"shop_api/internal/core/apperrors"
	"shop_api/internal/core/utils"
	"shop_api/internal/transport/view"
	"strings"
)

const (
	authHeaderKey = "Authorization"
	bearerPrefix  = "Bearer"
)

type AuthenticatorService interface {
	ValidateToken(ctx context.Context, token string) error
}

type JwtExtractor interface {
	ExtractRoleUnverified(tokenString string) (string, error)
}

type Authenticator struct {
	service   AuthenticatorService
	extractor JwtExtractor
}

func NewAuthenticator(
	service AuthenticatorService,
	extractor JwtExtractor,
) *Authenticator {
	return &Authenticator{
		service:   service,
		extractor: extractor,
	}
}

func (a Authenticator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		authValue := r.Header.Get(authHeaderKey)
		authValue = strings.TrimSpace(authValue)

		if authValue == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			utils.WriteJson(
				w,
				view.NewErrorResponse(fmt.Errorf("auth header is %v", apperrors.ErrEmpty)),
				http.StatusUnauthorized,
			)

			return
		}

		if len(authValue) < len(bearerPrefix) || !strings.EqualFold(authValue[:len(bearerPrefix)], bearerPrefix) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			utils.WriteJson(
				w,
				view.NewErrorResponse(fmt.Errorf("auth header is %v", apperrors.ErrInvalid)),
				http.StatusUnauthorized,
			)

			return
		}

		token := strings.TrimSpace(authValue[len(bearerPrefix):])
		if token == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			utils.WriteJson(
				w,
				view.NewErrorResponse(fmt.Errorf("token is %v", apperrors.ErrEmpty)),
				http.StatusUnauthorized,
			)

			return
		}

		if err := a.service.ValidateToken(ctx, token); err != nil {

			status := http.StatusUnauthorized
			if errors.Is(err, apperrors.ErrInternal) ||
				errors.Is(err, context.DeadlineExceeded) ||
				errors.Is(err, context.Canceled) {
				status = http.StatusInternalServerError
			} else {
				w.Header().Set("WWW-Authenticate", "Bearer")
			}

			utils.WriteJson(
				w,
				view.NewErrorResponse(err),
				status,
			)

			return
		}

		role, err := a.extractor.ExtractRoleUnverified(token)
		if err != nil {
			utils.WriteJson(
				w,
				view.NewErrorResponse(err),
				http.StatusInternalServerError,
			)

			return
		}

		ctxRole := utils.AddRoleToCtx(ctx, role)
		next.ServeHTTP(w, r.WithContext(ctxRole))
	})
}

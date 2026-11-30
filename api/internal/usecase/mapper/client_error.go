package mapper

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"shop_api/internal/core/apperrors"
)

// Map превращает ошибку gRPC-клиента в ошибку apperrors.
func ClientError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return err
	}

	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%w", apperrors.ErrInternal)
	}

	msg := st.Message()

	switch st.Code() {
	case codes.OK:
		return nil

	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", apperrors.ErrInvalidInput, msg)

	case codes.NotFound:
		return fmt.Errorf("%w: %s", apperrors.ErrNotFound, msg)

	case codes.AlreadyExists:
		return fmt.Errorf("%w: %s", apperrors.ErrAlreadyExists, msg)

	case codes.Aborted:
		return fmt.Errorf("%w: %s", apperrors.ErrConflict, msg)

	case codes.FailedPrecondition:
		return fmt.Errorf("%w: %s", apperrors.ErrExpired, msg)

	case codes.Unauthenticated:
		return apperrors.ErrUnauthorized // общий текст, без деталей

	case codes.PermissionDenied:
		return apperrors.ErrForbidden

	case codes.DeadlineExceeded:
		return context.DeadlineExceeded

	case codes.Canceled:
		return context.Canceled

	default: // Internal, Unavailable, Unknown и т.д.
		return apperrors.ErrInternal // сообщение сервера наружу не пускаем
	}
}

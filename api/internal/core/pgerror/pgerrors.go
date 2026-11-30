package pgerrors

import (
	"errors"
	"shop_api/internal/core/apperrors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func Map(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.ErrNotFound
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case pgerrcode.UniqueViolation:
			return apperrors.ErrAlreadyExists
		case pgerrcode.ForeignKeyViolation:
			return apperrors.ErrNotFound
		case pgerrcode.NotNullViolation:
			return apperrors.ErrInvalidInput
		case pgerrcode.CheckViolation:
			return apperrors.ErrInvalidInput
		}
	}

	return apperrors.ErrInternal

}

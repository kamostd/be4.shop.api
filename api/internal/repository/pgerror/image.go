package pgerror

import (
	"errors"
	"fmt"
	"shop_api/internal/core/apperrors"
	"shop_api/internal/repository/model"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func ImageMap(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.ErrNotFound
	}

	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if ok {
		switch pgErr.Code {
		case pgerrcode.NotNullViolation:
			switch pgErr.ColumnName {
			case model.ImagesImageColumn:
				return fmt.Errorf("%w: %s empty", apperrors.ErrEmpty, model.SupplierPhoneNumberColumn)
			}
		}
	}

	return apperrors.ErrInternal
}

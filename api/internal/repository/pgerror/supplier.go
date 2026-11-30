package pgerror

import (
	"errors"
	"fmt"
	"shop_api/internal/core/apperrors"
	"shop_api/internal/repository/model"
	"strings"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func SupplierMap(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.ErrNotFound
	}

	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if ok {
		switch pgErr.Code {
		case pgerrcode.UniqueViolation:
			switch pgErr.ConstraintName {
			case model.SupplierUniqueConstraintPhoneNumber:
				return fmt.Errorf("%w: %s not a unique", apperrors.ErrConflict, model.SupplierPhoneNumberColumn)
			}

		case pgerrcode.ForeignKeyViolation:
			switch pgErr.ConstraintName {
			case model.SupplierFkConstraintAddressId:
				return fmt.Errorf("%w: %s with id", apperrors.ErrNotFound, model.AddressTable)
			case model.ProductFkConstraintSupplierId:
				switch {
				case strings.HasPrefix(pgErr.Message, "update or delete"):
					return fmt.Errorf("%w: %s", apperrors.ErrConflict, model.SupplierTable)

				case strings.HasPrefix(pgErr.Message, "insert or update"):
					return fmt.Errorf("%w: %s with id", apperrors.ErrNotFound, model.SupplierTable)
				}

			case model.ProductFkConstraintImageId:
				return fmt.Errorf("%w: %s with id", apperrors.ErrNotFound, model.ImagesTable)
			}
		}
	}

	return apperrors.ErrInternal
}

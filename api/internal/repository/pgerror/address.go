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

func AddressMap(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.ErrNotFound
	}

	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if ok {
		switch pgErr.Code {
		case pgerrcode.UniqueViolation:
			switch pgErr.ConstraintName {
			case model.AddressUniqueAddressConstraint:
				return fmt.Errorf("%w: address address already exists", apperrors.ErrAlreadyExists)
			}

		}
	}

	return apperrors.ErrInternal
}

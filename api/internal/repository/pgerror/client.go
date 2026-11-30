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

func ClientMap(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.ErrNotFound
	}

	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if ok {
		switch pgErr.Code {
		case pgerrcode.CheckViolation:
			switch pgErr.ConstraintName {
			case model.ClientCheckBirthday:
				return fmt.Errorf("%w: %s less or eq current date", apperrors.ErrConflict, model.ClientBirthdayColumn)
			case model.ClientCheckGender:
				return fmt.Errorf("%w: %s not match the expected values", apperrors.ErrConflict, model.ClientGenderColumn)
			}

		case pgerrcode.ForeignKeyViolation:
			switch pgErr.ConstraintName {
			case model.ClientFkConstraintAddressId:
				return fmt.Errorf("%w: %s with id", apperrors.ErrNotFound, model.AddressTable)
			}
		}
	}

	return apperrors.ErrInternal
}

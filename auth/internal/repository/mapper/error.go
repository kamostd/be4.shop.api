package mapper

import (
	"context"
	"errors"
	"fmt"
	"grpc_auth/internal/core/apperrors"
	"grpc_auth/internal/repository/model"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var constraintField = map[string]string{
	model.UsersConstraintLoginKey: "login",
	model.UsersConstraintEmailKey: "email",
	model.UsersConstraintPhoneKey: "phone",

	model.UsersConstraintLoginLen:     "login",
	model.UsersConstraintNameLen:      "name",
	model.UsersConstraintSurnameLen:   "surname",
	model.UsersConstraintEmailLen:     "email",
	model.UsersConstraintEmailLower:   "email",
	model.UsersConstraintPhoneE164:    "phone",
	model.UsersConstraintHashNotEmpty: "password_hash",
	model.UsersConstraintRoleCheck:    "role",
}

func MapError(op string, err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", op, apperrors.ErrExpired)
	}
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("%s: %w", op, apperrors.ErrInternal)
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, apperrors.ErrNotFound)
	}
	if errors.Is(err, pgx.ErrTooManyRows) {
		return fmt.Errorf("%s: %w", op, apperrors.ErrConflict)
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		field := constraintField[pgErr.ConstraintName]
		if field == "" {
			field = pgErr.ColumnName
		}

		switch pgErr.Code {
		case pgerrcode.UniqueViolation:
			return fmt.Errorf("%s: %s: %w", op, field, apperrors.ErrAlreadyExists)
		case pgerrcode.NotNullViolation:
			return fmt.Errorf("%s: %s: %w", op, field, apperrors.ErrEmpty)
		case pgerrcode.CheckViolation:
			return fmt.Errorf("%s: %s: %w", op, field, apperrors.ErrInvalid)
		case pgerrcode.StringDataRightTruncationDataException:
			return fmt.Errorf("%s: %w", op, apperrors.ErrTooLong)
		case pgerrcode.InvalidTextRepresentation:
			return fmt.Errorf("%s: %w", op, apperrors.ErrType)
		case pgerrcode.ForeignKeyViolation:
			return fmt.Errorf("%s: %s: %w", op, field, apperrors.ErrInvalidInput)
		case pgerrcode.SerializationFailure, pgerrcode.DeadlockDetected:
			return fmt.Errorf("%s: %w", op, apperrors.ErrConflict)
		}
	}

	return fmt.Errorf("%s: %w: %v", op, apperrors.ErrInternal, err)
}

func MapCollectError(op string, err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: collect: %w", op, apperrors.ErrNotFound)
	}

	return fmt.Errorf("%s: collect: %w", op, apperrors.ErrInternal)
}

func MapBuildError(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: build query: %w", op, apperrors.ErrInternal)
}

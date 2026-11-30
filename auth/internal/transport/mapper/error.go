package mapper

import (
	"context"
	"errors"
	"fmt"
	"grpc_auth/internal/core/apperrors"

	"buf.build/go/protovalidate"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func AuthToGrpc(err error) error {
	if err == nil {
		return nil
	}

	if st, ok := status.FromError(err); ok {
		return st.Err()
	}

	switch {
	case errors.Is(err, apperrors.ErrTooLong),
		errors.Is(err, apperrors.ErrType),
		errors.Is(err, apperrors.ErrSyntax):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, apperrors.ErrInvalidInput),
		errors.Is(err, apperrors.ErrInvalid),
		errors.Is(err, apperrors.ErrNotFound),
		errors.Is(err, apperrors.ErrEmpty):
		return status.Error(codes.Unauthenticated, err.Error())

	case errors.Is(err, apperrors.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, apperrors.ErrConflict):
		return status.Error(codes.Aborted, err.Error())

	case errors.Is(err, apperrors.ErrExpired):
		return status.Error(codes.FailedPrecondition, err.Error())

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func ResetToGrpc(err error) error {
	switch {
	case errors.Is(err, apperrors.ErrInvalidInput),
		errors.Is(err, apperrors.ErrInvalid),

		errors.Is(err, apperrors.ErrEmpty),
		errors.Is(err, apperrors.ErrTooLong),
		errors.Is(err, apperrors.ErrType),
		errors.Is(err, apperrors.ErrSyntax):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, apperrors.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, apperrors.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, apperrors.ErrConflict):
		return status.Error(codes.Aborted, err.Error())

	case errors.Is(err, apperrors.ErrExpired):
		return status.Error(codes.FailedPrecondition, err.Error())

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func FromProtovalidate(err error) error {
	if err == nil {
		return nil
	}

	var ve *protovalidate.ValidationError
	if errors.As(err, &ve) {
		errs := make([]error, 0, len(ve.Violations))
		for _, v := range ve.Violations {
			errs = append(errs, fmt.Errorf("%w: field %q: %s",
				ruleToErr(v.Proto.GetRuleId()),
				protovalidate.FieldPathString(v.Proto.GetField()),
				v.Proto.GetMessage(),
			))
		}
		return errors.Join(errs...)
	}

	return fmt.Errorf("%w: %v", apperrors.ErrInternal, err)
}

package utils

import (
	"context"

	"github.com/google/uuid"
)

type ctxAuthIdKey int
type ctxAuthRoleKey int

const userIDKey ctxAuthIdKey = 0
const userRoleKey ctxAuthRoleKey = 1

func UserIdFromCtx(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)

	return id, ok
}

func AddIdToCtx(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

func UserRoleFromCtx(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(userRoleKey).(string)

	return role, ok
}

func AddRoleToCtx(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, userRoleKey, role)
}

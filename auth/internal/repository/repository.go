package repository

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"grpc_auth/internal/core/postgres/client"
	"grpc_auth/internal/domain"
	"grpc_auth/internal/domain/notification"
	"grpc_auth/internal/domain/types"
	"grpc_auth/internal/repository/mapper"
	"grpc_auth/internal/repository/model"
	"grpc_auth/internal/repository/querys"
)

type UserRepository struct {
	client client.DBTX
	logger *zap.Logger
}

func NewUserRepository(client client.DBTX, logger *zap.Logger) *UserRepository {
	return &UserRepository{client: client, logger: logger}
}

func (u UserRepository) SaveUser(ctx context.Context, user domain.Registration) error {
	const op = "save user"

	row := mapper.RegistrationToModel(user)

	query, args, err := squirrel.
		Insert(model.UsersTable).
		Columns(
			model.UsersColID,
			model.UsersColLogin,
			model.UsersColName,
			model.UsersColSurname,
			model.UsersColEmail,
			model.UsersColPhone,
			model.UsersColPasswordHash,
			model.UsersColRole,
		).
		Values(row.ID, row.Login, row.Name, row.Surname, row.Email, row.Phone, row.PasswordHash, row.Role).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		u.logger.Error("build query", zap.String("op", op), zap.Error(err))
		return mapper.MapBuildError(op, err)
	}

	if _, err := u.client.Exec(ctx, query, args...); err != nil {
		u.logger.Error("exec", zap.String("op", op), zap.Error(err))
		return mapper.MapError(op, err)
	}

	return nil
}

func (u UserRepository) FindAuthByLogin(ctx context.Context, login types.Login) (domain.Auth, error) {
	const op = "find auth by login"

	query, args, err := squirrel.
		Select(
			model.UsersColID,
			model.UsersColRole,
			model.UsersColLogin,
			model.UsersColPasswordHash,
		).
		From(model.UsersTable).
		Where(squirrel.Eq{model.UsersColLogin: login.String()}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		u.logger.Error("build query", zap.String("op", op), zap.Error(err))
		return domain.Auth{}, mapper.MapBuildError(op, err)
	}

	rows, err := u.client.Query(ctx, query, args...)
	if err != nil {
		u.logger.Error("query", zap.String("op", op), zap.Error(err))
		return domain.Auth{}, mapper.MapError(op, err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[querys.Auth])
	if err != nil {
		u.logger.Error("collect", zap.String("op", op), zap.Error(err))

		return domain.Auth{}, mapper.MapCollectError(op, err)
	}

	return mapper.AuthToDomain(row), nil
}

func (u UserRepository) ChangePasswordByEmail(
	ctx context.Context,
	hash types.Password,
	email types.Email,
) (notification.PasswordChange, error) {
	const op = "change password by email"

	query, args, err := squirrel.
		Update(model.UsersTable).
		Set(model.UsersColPasswordHash, hash.String()).
		Where(squirrel.Eq{model.UsersColEmail: email.String()}).
		Suffix(fmt.Sprintf(
			`RETURNING "%s", "%s", "%s", "%s", "%s"`,
			model.UsersColName,
			model.UsersColSurname,
			model.UsersColEmail,
			model.UsersColLogin,
			model.UsersColPasswordHash,
		)).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		u.logger.Error("build query", zap.String("op", op), zap.Error(err))
		return notification.PasswordChange{}, mapper.MapBuildError(op, err)
	}

	rows, err := u.client.Query(ctx, query, args...)
	if err != nil {
		u.logger.Error("exec", zap.String("op", op), zap.Error(err))
		return notification.PasswordChange{}, mapper.MapError(op, err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[querys.PasswordChange])
	if err != nil {
		u.logger.Error("collect", zap.String("op", op), zap.Error(err))

		return notification.PasswordChange{}, mapper.MapCollectError(op, err)
	}

	return mapper.PasswordChangeToDomain(row), nil
}

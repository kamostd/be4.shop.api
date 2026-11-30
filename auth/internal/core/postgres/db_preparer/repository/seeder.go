package repository

import (
	"context"
	"errors"
	"grpc_auth/internal/core/postgres/client"
	"grpc_auth/internal/domain"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
)

const (
	UsersTable = "users"

	UsersColID           = "id"
	UsersColLogin        = "login"
	UsersColName         = "name"
	UsersColSurname      = "surname"
	UsersColEmail        = "email"
	UsersColPhone        = "phone"
	UsersColPasswordHash = "password_hash"
	UsersColRole         = "role"
	UsersColCreatedAt    = "created_at"
	UsersColUpdatedAt    = "updated_at"
)

type UserRow struct {
	ID           uuid.UUID `db:"id"`
	Login        string    `db:"login"`
	Name         string    `db:"name"`
	Surname      string    `db:"surname"`
	Email        string    `db:"email"`
	Phone        string    `db:"phone"`
	PasswordHash string    `db:"password_hash"`
	Role         string    `db:"role"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type SeederRepository struct {
	client client.DBTX
	logger *zap.Logger
}

func NewSeederRepository(
	client client.DBTX,
	logger *zap.Logger,
) *SeederRepository {
	return &SeederRepository{
		client: client,
		logger: logger,
	}
}

func (s SeederRepository) ApplyUsersSeeds(ctx context.Context, users []domain.Registration) error {
	queryBuilder := squirrel.
		Insert(UsersTable).
		Columns(
			UsersColID,
			UsersColLogin,
			UsersColName,
			UsersColSurname,
			UsersColEmail,
			UsersColPhone,
			UsersColPasswordHash,
			UsersColRole,
		)

	for _, user := range users {
		queryBuilder = queryBuilder.Values(
			user.Id,
			user.Login,
			user.Name,
			user.Surname,
			user.Email,
			user.Phone,
			user.Password,
			user.Role,
		)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return err
	}

	if _, err := s.client.Exec(ctx, query, args...); err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code != pgerrcode.UniqueViolation {
			return err
		}
	}

	return nil
}

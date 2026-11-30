package repository

import (
	"context"
	"grpc_auth/internal/core/postgres/client"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

const (
	migrationTable = "schema_migrations"

	versionCol = "version"
	dirtyCol   = "dirty"
)

type MigrationRow struct {
	Version int  `db:"version"`
	Dirty   bool `db:"dirty"`
}

type MigratorRepository struct {
	client client.DBTX
}

func NewMigratorRepository(client client.DBTX) *MigratorRepository {
	return &MigratorRepository{
		client: client,
	}
}

func (m MigratorRepository) GetVersion(ctx context.Context) (int, bool, error) {
	query, args, err := squirrel.
		Select(versionCol, dirtyCol).
		From(migrationTable).
		Limit(1).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		return 0, false, err
	}

	rows, err := m.client.Query(ctx, query, args...)
	if err != nil {
		return 0, false, err
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[MigrationRow])
	if err != nil {
		return 0, false, err
	}

	return row.Version, row.Dirty, nil
}

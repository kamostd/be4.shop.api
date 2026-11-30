package repository

import (
	"context"
	"fmt"
	"shop_api/internal/core/apperrors"
	"shop_api/internal/core/postgres"
	"shop_api/internal/domain"
	"shop_api/internal/repository/mapper"
	models "shop_api/internal/repository/model"
	"shop_api/internal/repository/pgerror"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type ClientRepository struct {
	client postgres.DBTX
	getter postgres.CtxGetter
	logger *zap.Logger
}

func NewClientRepository(client postgres.DBTX, getter postgres.CtxGetter, logger *zap.Logger) *ClientRepository {
	return &ClientRepository{
		client: client,
		getter: getter,
		logger: logger,
	}
}

func (c ClientRepository) Save(ctx context.Context, client domain.Client) (uuid.UUID, error) {
	query := `
		INSERT INTO client (id, client_name, client_surname, birthday, gender, registration_date, address_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id
	`

	db := c.getter.DefaultTrOrDB(ctx, c.client)

	var id uuid.UUID
	if err := db.QueryRow(ctx,
		query,
		client.ID(),
		client.Name(),
		client.Surname(),
		client.Birthday(),
		client.Gender().String(),
		client.RegistrationDate(),
		client.AddressId(),
	).Scan(&id); err != nil {
		c.logger.Error(
			"query failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return uuid.Nil, pgerror.ClientMap(err)
	}

	return id, nil
}

func (c ClientRepository) DeleteById(ctx context.Context, clientId uuid.UUID) error {
	query := `DELETE FROM client WHERE id = $1`

	db := c.getter.DefaultTrOrDB(ctx, c.client)

	tag, err := db.Exec(ctx, query, clientId)
	if err != nil {
		c.logger.Error(
			"query failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return pgerror.ClientMap(err)
	}

	if tag.RowsAffected() == 0 {
		c.logger.Error(
			"client not found",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.String("client_id", clientId.String()),
			zap.Error(apperrors.ErrNotFound),
		)

		return fmt.Errorf("client repository: delete: client %s: %w", clientId, apperrors.ErrNotFound)
	}

	return nil
}

func (c ClientRepository) FindClientByNameAndSurname(ctx context.Context, name, surname string) ([]domain.Client, error) {
	query := `
		SELECT
			id,
			client_name,
			client_surname,
			birthday,
			gender,
			registration_date,
			address_id
		FROM client
		WHERE client_name = $1
		  AND client_surname = $2
		ORDER BY registration_date, id
	`

	db := c.getter.DefaultTrOrDB(ctx, c.client)

	rows, err := db.Query(ctx, query, name, surname)
	if err != nil {
		c.logger.Error(
			"query failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return nil, pgerror.ClientMap(err)
	}

	rowModels, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Client])
	if err != nil {
		c.logger.Error(
			"scan failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return nil, pgerror.ClientMap(err)
	}

	clients, err := mapper.ClientsRowToDomains(rowModels)
	if err != nil {
		c.logger.Error(
			"mapping failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return nil, err
	}

	return clients, nil
}

func (c ClientRepository) ListClient(ctx context.Context, limit, offset int) ([]domain.Client, error) {
	query := `
		SELECT
			id,
			client_name,
			client_surname,
			birthday,
			gender,
			registration_date,
			address_id
		FROM client
		ORDER BY registration_date, id
		LIMIT $1 OFFSET $2
	`

	var limitArg *int
	if limit > 0 {
		limitArg = &limit
	}
	if offset < 0 {
		offset = 0
	}

	db := c.getter.DefaultTrOrDB(ctx, c.client)

	rows, err := db.Query(ctx, query, limitArg, offset)
	if err != nil {
		c.logger.Error(
			"query failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return nil, pgerror.ClientMap(err)
	}

	rowModels, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Client])
	if err != nil {
		c.logger.Error(
			"scan failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return nil, pgerror.ClientMap(err)
	}

	clients, err := mapper.ClientsRowToDomains(rowModels)
	if err != nil {
		c.logger.Error(
			"mapping failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return nil, err
	}

	return clients, nil
}

func (c ClientRepository) UpdateClientAddress(ctx context.Context, clientID uuid.UUID, addressId uuid.UUID) error {
	query := `UPDATE client SET address_id = $1 WHERE id = $2`

	db := c.getter.DefaultTrOrDB(ctx, c.client)

	tag, err := db.Exec(ctx, query, addressId, clientID)
	if err != nil {
		c.logger.Error(
			"query failed",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.Error(err),
		)

		return pgerror.ClientMap(err)
	}

	if tag.RowsAffected() == 0 {
		c.logger.Error(
			"client not found",
			zap.String("repository", "client"),
			zap.String("query", query),
			zap.String("client_id", clientID.String()),
			zap.Error(apperrors.ErrNotFound),
		)

		return fmt.Errorf("client repository: update address: client %s: %w", clientID, apperrors.ErrNotFound)
	}

	return nil
}

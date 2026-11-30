package repository

import (
	"context"
	"shop_api/internal/core/postgres"
	"shop_api/internal/domain"
	"shop_api/internal/repository/pgerror"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AddressRepository struct {
	client postgres.DBTX
	getter postgres.CtxGetter
	logger *zap.Logger
}

func NewAddressRepository(
	client postgres.DBTX,
	getter postgres.CtxGetter,
	logger *zap.Logger) *AddressRepository {
	return &AddressRepository{
		client: client,
		logger: logger,
		getter: getter,
	}
}

func (a *AddressRepository) Create(ctx context.Context, addr domain.Address) (uuid.UUID, error) {
	query := `
		INSERT INTO address (id, country, city, street)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT ON CONSTRAINT unique_address
		DO NOTHING
		RETURNING id;
	`
	db := a.getter.DefaultTrOrDB(ctx, a.client)

	var id uuid.UUID
	if err := db.QueryRow(ctx,
		query,
		addr.ID(), addr.Country(), addr.City(), addr.Street(),
	).Scan(&id); err != nil {
		a.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return uuid.Nil, pgerror.AddressMap(err)
	}

	return id, nil
}

func (a *AddressRepository) FindByAddress(
	ctx context.Context,
	country string,
	city string,
	street string,
) (uuid.UUID, error) {
	query := `
		SELECT id FROM address
		WHERE country = $1 AND city = $2 AND street = $3
	`

	db := a.getter.DefaultTrOrDB(ctx, a.client)

	var id uuid.UUID
	if err := db.QueryRow(ctx, query, country, city, street).Scan(&id); err != nil {
		a.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return uuid.Nil, pgerror.AddressMap(err)
	}

	return id, nil
}

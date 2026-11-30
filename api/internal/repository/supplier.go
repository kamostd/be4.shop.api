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

type SupplierRepository struct {
	client postgres.DBTX
	getter postgres.CtxGetter
	logger *zap.Logger
}

func NewSupplierRepository(
	client postgres.DBTX,
	getter postgres.CtxGetter,
	logger *zap.Logger,
) *SupplierRepository {
	return &SupplierRepository{
		client: client,
		getter: getter,
		logger: logger,
	}
}

func (r SupplierRepository) Save(ctx context.Context, supplier domain.Supplier) (uuid.UUID, error) {
	query := `
		INSERT INTO supplier (id, name, address_id, phone_number)
		VALUES ($1, $2, $3, $4)
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	if _, err := db.Exec(ctx,
		query,
		supplier.ID(), supplier.Name(), supplier.AddressID(), supplier.PhoneNumber().String(),
	); err != nil {
		return uuid.Nil, pgerror.SupplierMap(err)
	}

	return supplier.ID(), nil
}

func (r SupplierRepository) UpdateSupplierAddress(ctx context.Context, supplierID uuid.UUID, addressId uuid.UUID) error {
	query := `UPDATE supplier SET address_id = $1 WHERE id = $2`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	tag, err := db.Exec(ctx, query, addressId, supplierID)
	if err != nil {
		return pgerror.SupplierMap(err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("supplier repository: update address: supplier %s: %w", supplierID, apperrors.ErrNotFound)
	}

	return nil
}

func (r SupplierRepository) DeleteById(ctx context.Context, supplierID uuid.UUID) error {
	query := `DELETE FROM supplier WHERE id = $1`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	tag, err := db.Exec(ctx, query, supplierID)
	if err != nil {
		return pgerror.SupplierMap(err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("supplier repository: delete: supplier %s: %w", supplierID, apperrors.ErrNotFound)
	}

	return nil
}

func (r SupplierRepository) FindById(ctx context.Context, supplierID uuid.UUID) (domain.Supplier, error) {
	query := `
		SELECT id, name, address_id, phone_number
		FROM supplier
		WHERE id = $1
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	rows, err := db.Query(ctx, query, supplierID)
	if err != nil {
		return domain.Supplier{}, pgerror.SupplierMap(err)
	}

	model, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Supplier])
	if err != nil {
		return domain.Supplier{}, pgerror.SupplierMap(err)
	}

	return mapper.SupplierRowToDomain(model), nil
}

func (r SupplierRepository) ListSuppliers(ctx context.Context) ([]domain.Supplier, error) {
	query := `
		SELECT id, name, address_id, phone_number
		FROM supplier
		ORDER BY name, id
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, pgerror.SupplierMap(err)
	}

	ms, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Supplier])
	if err != nil {
		return nil, pgerror.SupplierMap(err)
	}

	return mapper.SuppliersRowToDomains(ms), nil
}

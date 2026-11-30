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

type ProductRepository struct {
	client postgres.DBTX
	getter postgres.CtxGetter
	logger *zap.Logger
}

func NewProductRepository(
	client postgres.DBTX,
	getter postgres.CtxGetter,
	logger *zap.Logger,
) *ProductRepository {
	return &ProductRepository{
		client: client,
		logger: logger,
		getter: getter,
	}
}

const selectColumns = `
	id, name, category, price, available_stock,
	last_update_date, supplier_id, image_id
`

func (r *ProductRepository) Create(ctx context.Context, p domain.Product) (uuid.UUID, error) {
	query := `
		INSERT INTO product
			(` + selectColumns + `)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id	
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	var id uuid.UUID
	if err := db.QueryRow(ctx, query,
		p.ID(),
		p.Name(),
		p.Category(),
		p.Price(),
		p.AvailableStock(),
		p.LastUpdateDate(),
		p.SupplierID(),
		p.ImageID(),
	).Scan(&id); err != nil {
		r.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return uuid.Nil, pgerror.ProductMap(err)
	}

	return id, nil
}

func (r *ProductRepository) UpdateStock(
	ctx context.Context,
	id uuid.UUID,
	newStock int,
) error {
	query := `
		UPDATE product
		SET available_stock = $2,
		last_update_date = CURRENT_DATE
		WHERE id = $1 
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	tag, err := db.Exec(ctx, query, id, newStock)
	if err != nil {
		r.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)
		return pgerror.ProductMap(err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}

	return fmt.Errorf("available_stock: %w", apperrors.ErrNotFound)
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	query := `SELECT ` + selectColumns + ` FROM product WHERE id = $1`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	rows, err := db.Query(ctx, query, id)
	if err != nil {
		r.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return domain.Product{}, pgerror.ProductMap(err)
	}

	model, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Product])
	if err != nil {
		return domain.Product{}, pgerror.ProductMap(err)
	}

	return mapper.ProductToDomain(model), nil
}

func (r *ProductRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	query := `SELECT ` + selectColumns + ` FROM product WHERE id = $1 FOR UPDATE`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	rows, err := db.Query(ctx, query, id)
	if err != nil {
		r.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return domain.Product{}, pgerror.ProductMap(err)
	}

	model, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Product])
	if err != nil {
		r.logger.Error(
			"collect failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return domain.Product{}, pgerror.ProductMap(err)
	}

	return mapper.ProductToDomain(model), nil
}

func (r *ProductRepository) ListAvailable(ctx context.Context) ([]domain.Product, error) {
	query := `SELECT ` + selectColumns + ` FROM product
		WHERE available_stock > 0
		ORDER BY name
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	rows, err := db.Query(ctx, query)
	if err != nil {
		r.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return nil, pgerror.ProductMap(err)
	}

	model, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Product])
	if err != nil {
		r.logger.Error(
			"collect failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return nil, pgerror.ProductMap(err)
	}

	return mapper.ProductsToDomain(model), nil
}

func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM product WHERE id = $1`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	tag, err := db.Exec(ctx, query, id)
	if err != nil {
		r.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return pgerror.ProductMap(err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("product %s: %w", id, apperrors.ErrNotFound)
	}

	return nil
}

func (r *ProductRepository) UpdateImageId(ctx context.Context, productID, imageID uuid.UUID) error {
	query := `
		UPDATE product
		SET image_id = $2,
		last_update_date = CURRENT_DATE
		WHERE id = $1
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	tag, err := db.Exec(ctx, query, productID, imageID)
	if err != nil {
		r.logger.Error(
			"query failed",
			zap.String("query", query),
			zap.Error(err),
		)

		return pgerror.ProductMap(err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}

	return nil
}

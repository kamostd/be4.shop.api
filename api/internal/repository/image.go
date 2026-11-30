package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"shop_api/internal/core/apperrors"
	"shop_api/internal/core/postgres"
	"shop_api/internal/domain"
	"shop_api/internal/repository/mapper"
	models "shop_api/internal/repository/model"
	"shop_api/internal/repository/pgerror"
)

type ImageRepository struct {
	client postgres.DBTX
	getter postgres.CtxGetter
	logger *zap.Logger
}

func NewImageRepository(client postgres.DBTX, getter postgres.CtxGetter, logger *zap.Logger) *ImageRepository {
	return &ImageRepository{
		client: client,
		getter: getter,
		logger: logger,
	}
}

func (r ImageRepository) Save(ctx context.Context, image domain.Image) (uuid.UUID, error) {
	query := `
		INSERT INTO images (id, image)
		VALUES ($1, $2)
		RETURNING id
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	var id uuid.UUID
	if err := db.QueryRow(ctx, query, image.ID(), image.Data()).Scan(&id); err != nil {
		return uuid.Nil, pgerror.ImageMap(err)
	}

	return id, nil
}

func (r ImageRepository) UpdateImage(ctx context.Context, imageID uuid.UUID, data []byte) error {
	query := `UPDATE images SET image = $1 WHERE id = $2`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	tag, err := db.Exec(ctx, query, data, imageID)
	if err != nil {
		return pgerror.ImageMap(err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("image repository: update: image %s: %w", imageID, apperrors.ErrNotFound)
	}

	return nil
}

func (r ImageRepository) DeleteById(ctx context.Context, imageID uuid.UUID) error {
	query := `DELETE FROM images WHERE id = $1`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	tag, err := db.Exec(ctx, query, imageID)
	if err != nil {
		return pgerror.ImageMap(err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("image repository: delete: image %s: %w", imageID, apperrors.ErrNotFound)
	}

	return nil
}

func (r ImageRepository) FindByProductId(ctx context.Context, productID uuid.UUID) (domain.Image, error) {
	query := `
		SELECT i.id, i.image
		FROM images i
		JOIN product p ON p.image_id = i.id
		WHERE p.id = $1
	`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	rows, err := db.Query(ctx, query, productID)
	if err != nil {
		return domain.Image{}, pgerror.ImageMap(err)
	}

	model, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Image])
	if err != nil {

		return domain.Image{}, pgerror.ImageMap(err)
	}

	return mapper.ImageRowToDomain(model), nil
}

func (r ImageRepository) FindById(ctx context.Context, imageID uuid.UUID) (domain.Image, error) {
	query := `SELECT id, image FROM images WHERE id = $1`

	db := r.getter.DefaultTrOrDB(ctx, r.client)

	rows, err := db.Query(ctx, query, imageID)
	if err != nil {
		return domain.Image{}, pgerror.ImageMap(err)
	}

	model, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Image])
	if err != nil {

		return domain.Image{}, pgerror.ImageMap(err)
	}

	return mapper.ImageRowToDomain(model), nil
}

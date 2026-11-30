package usecase

import (
	"context"
	"fmt"
	"shop_api/internal/domain"

	"github.com/avito-tech/go-transaction-manager/trm/v2"
	"github.com/google/uuid"
)

type ProductChangeImageRepository interface {
	UpdateImageId(ctx context.Context, productID uuid.UUID, imageID uuid.UUID) error
}

type ImageRepository interface {
	DeleteById(ctx context.Context, imageID uuid.UUID) error
	FindById(ctx context.Context, imageID uuid.UUID) (domain.Image, error)
	FindByProductId(ctx context.Context, productID uuid.UUID) (domain.Image, error)
	Save(ctx context.Context, image domain.Image) (uuid.UUID, error)
	UpdateImage(ctx context.Context, imageID uuid.UUID, data []byte) error
}

type ImageUsecase struct {
	imageRepository   ImageRepository
	productRepository ProductChangeImageRepository
	txManager         trm.Manager
}

func NewImageUsecase(
	imageRepository ImageRepository,
	productRepository ProductChangeImageRepository,
	txManager trm.Manager,
) *ImageUsecase {
	return &ImageUsecase{
		imageRepository:   imageRepository,
		productRepository: productRepository,
		txManager:         txManager,
	}
}

func (i ImageUsecase) AddImage(ctx context.Context, image domain.Image, productId uuid.UUID) (uuid.UUID, error) {
	var imageID uuid.UUID

	err := i.txManager.Do(ctx, func(ctx context.Context) error {
		id, err := i.imageRepository.Save(ctx, image)
		if err != nil {
			return fmt.Errorf("save image: %w", err)
		}

		if err := i.productRepository.UpdateImageId(ctx, productId, id); err != nil {
			return fmt.Errorf("attach image to product: %w", err)
		}

		imageID = id
		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	return imageID, nil
}

func (i ImageUsecase) ChangeImage(ctx context.Context, image domain.Image) error {
	if err := i.imageRepository.UpdateImage(ctx, image.ID(), image.Data()); err != nil {
		return fmt.Errorf("update image: %w", err)
	}
	return nil
}

func (i ImageUsecase) DeleteImage(ctx context.Context, imageId uuid.UUID) error {
	if err := i.imageRepository.DeleteById(ctx, imageId); err != nil {
		return fmt.Errorf("delete image: %w", err)
	}
	return nil
}

func (i ImageUsecase) FindImageByProductId(ctx context.Context, productId uuid.UUID) (domain.Image, error) {
	image, err := i.imageRepository.FindByProductId(ctx, productId)
	if err != nil {
		return domain.Image{}, fmt.Errorf("find image by product id: %w", err)
	}
	return image, nil
}

func (i ImageUsecase) FindImageById(ctx context.Context, imageId uuid.UUID) (domain.Image, error) {
	image, err := i.imageRepository.FindById(ctx, imageId)
	if err != nil {
		return domain.Image{}, fmt.Errorf("find image: %w", err)
	}
	return image, nil
}

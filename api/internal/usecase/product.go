package usecase

import (
	"context"
	"fmt"
	"shop_api/internal/domain"

	"github.com/avito-tech/go-transaction-manager/trm/v2"
	"github.com/google/uuid"
)

type ProductRepository interface {
	Create(ctx context.Context, p domain.Product) (uuid.UUID, error)
	UpdateStock(ctx context.Context, id uuid.UUID, newStock int) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error)
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (domain.Product, error)
	ListAvailable(ctx context.Context) ([]domain.Product, error)
}

type ProductUsecase struct {
	productRepository ProductRepository
	txManager         trm.Manager
}

func NewProductUsecase(repo ProductRepository, txManager trm.Manager) *ProductUsecase {
	return &ProductUsecase{
		productRepository: repo,
		txManager:         txManager,
	}
}

func (p ProductUsecase) AddProduct(ctx context.Context, product domain.Product) (uuid.UUID, error) {
	id, err := p.productRepository.Create(ctx, product)

	if err != nil {
		return uuid.Nil, fmt.Errorf("create product: %w", err)
	}

	return id, nil
}

func (p ProductUsecase) DecreaseProduct(ctx context.Context, productId uuid.UUID, quantity int) (domain.Product, error) {
	var result domain.Product

	if err := p.txManager.Do(ctx, func(ctx context.Context) error {
		product, err := p.productRepository.GetByIDForUpdate(ctx, productId)
		if err != nil {
			return fmt.Errorf("get product for update: %w", err)
		}

		if err := product.DecreaseStock(quantity); err != nil {
			return fmt.Errorf("decrease stock: %w", err)
		}

		if err := p.productRepository.UpdateStock(ctx, productId, product.AvailableStock()); err != nil {
			return fmt.Errorf("update stock: %w", err)
		}

		result = product
		return nil
	}); err != nil {
		return domain.Product{}, err
	}

	return result, nil
}

func (p ProductUsecase) FindProductById(ctx context.Context, productId uuid.UUID) (domain.Product, error) {
	product, err := p.productRepository.GetByID(ctx, productId)
	if err != nil {
		return domain.Product{}, fmt.Errorf("get product: %w", err)
	}

	return product, nil
}

func (p ProductUsecase) ListAvailableProducts(ctx context.Context) ([]domain.Product, error) {
	products, err := p.productRepository.ListAvailable(ctx)
	if err != nil {
		return nil, fmt.Errorf("list available products: %w", err)
	}

	return products, nil
}

func (p ProductUsecase) DeleteProductById(ctx context.Context, productId uuid.UUID) error {
	if err := p.productRepository.Delete(ctx, productId); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	return nil
}

package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"shop_api/internal/core/apperrors"
)

type Product struct {
	id             uuid.UUID
	name           string
	category       string
	price          decimal.Decimal
	availableStock int
	lastUpdateDate time.Time
	supplierID     uuid.UUID
	imageID        *uuid.UUID
}

func NewProduct(
	name, category string,
	price decimal.Decimal,
	availableStock int,
	lastUpdateDate time.Time,
	supplierID uuid.UUID,
	imageID *uuid.UUID,
) (Product, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Product{}, fmt.Errorf("product: id: %w", err)

	}
	p := Product{
		id:             id,
		name:           strings.TrimSpace(name),
		category:       strings.TrimSpace(category),
		price:          price,
		availableStock: availableStock,
		lastUpdateDate: lastUpdateDate,
		supplierID:     supplierID,
		imageID:        imageID,
	}

	if err := p.validate(); err != nil {
		return Product{}, err
	}

	return p, nil
}

// RestoreProduct восстанавливает товар из хранилища без валидации.
// Использовать только в слое репозитория.
func RestoreProduct(
	id uuid.UUID,
	name, category string,
	price decimal.Decimal,
	availableStock int,
	lastUpdateDate time.Time,
	supplierID uuid.UUID,
	imageID *uuid.UUID,
) Product {
	return Product{
		id:             id,
		name:           name,
		category:       category,
		price:          price,
		availableStock: availableStock,
		lastUpdateDate: lastUpdateDate,
		supplierID:     supplierID,
		imageID:        imageID,
	}
}

func (p *Product) validate() error {
	switch {
	case p.id == uuid.Nil:
		return fmt.Errorf("id: %w", apperrors.ErrEmpty)
	case p.name == "":
		return fmt.Errorf("name: %w", apperrors.ErrEmpty)
	case p.category == "":
		return fmt.Errorf("category: %w", apperrors.ErrEmpty)
	case p.price.LessThan(decimal.New(0, 0)):
		return fmt.Errorf("price: %w", apperrors.ErrInvalid)
	case p.availableStock < 0:
		return fmt.Errorf("available_stock: %w", apperrors.ErrInvalid)
	case p.supplierID == uuid.Nil:
		return fmt.Errorf("supplier_id: %w", apperrors.ErrEmpty)
	}

	return nil
}

func (p *Product) ID() uuid.UUID             { return p.id }
func (p *Product) Name() string              { return p.name }
func (p *Product) Category() string          { return p.category }
func (p *Product) Price() decimal.Decimal    { return p.price }
func (p *Product) AvailableStock() int       { return p.availableStock }
func (p *Product) LastUpdateDate() time.Time { return p.lastUpdateDate }
func (p *Product) SupplierID() uuid.UUID     { return p.supplierID }
func (p *Product) ImageID() *uuid.UUID       { return p.imageID }

// IncreaseStock увеличивает остаток товара (закупка, возврат).
// Дата последней закупки обновляется на переданное время.
func (p *Product) IncreaseStock(quantity int, at time.Time) error {
	if quantity <= 0 {
		return fmt.Errorf("quantity: %w", apperrors.ErrInvalid)
	}
	p.availableStock += quantity
	p.lastUpdateDate = at
	return nil
}

// DecreaseStock уменьшает остаток товара (продажа, списание).
// Если товара недостаточно, остаток не меняется.
func (p *Product) DecreaseStock(quantity int) error {
	if quantity <= 0 {
		return fmt.Errorf("quantity: %w", apperrors.ErrInvalid)
	}
	if p.availableStock < quantity {
		return fmt.Errorf("available_stock: insufficient: %w", apperrors.ErrConflict)
	}
	p.availableStock -= quantity

	now, err := time.Parse(time.DateOnly, time.Now().Format(time.DateOnly))
	if err != nil {
		return apperrors.ErrInternal
	}

	p.lastUpdateDate = now

	return nil
}

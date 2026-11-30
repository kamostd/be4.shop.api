package view

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ProductRequest struct {
	Name           string          `json:"name"             example:"Холодильник Bosch KGN39"`
	Category       string          `json:"category"         example:"Холодильники"`
	Price          decimal.Decimal `json:"price"            swaggertype:"number" example:"64999.90"`
	AvailableStock int             `json:"available_stock"  minimum:"0" example:"15"`
	SupplierID     uuid.UUID       `json:"supplier_id"      swaggertype:"string" format:"uuid" example:"c7d3a5e1-2f4b-4a8c-b6d9-1e0f3a5b7c92"`
	ImageID        *uuid.UUID      `json:"image_id"         swaggertype:"string" format:"uuid" example:"e5b1f3a7-8c2d-4d6e-a9f0-3b7c1d5e9a24"`
}

type ProductResponse struct {
	Id             uuid.UUID       `json:"id"               swaggertype:"string" format:"uuid" example:"b2e4d6f8-1a3c-4b5d-8e7f-9a0c2e4d6f81"`
	Name           string          `json:"name"             example:"Холодильник Bosch KGN39"`
	Category       string          `json:"category"         example:"Холодильники"`
	Price          decimal.Decimal `json:"price"            example:"64999.9"`
	AvailableStock int             `json:"available_stock"  example:"15"`
	LastUpdateDate Date            `json:"last_update_date" swaggertype:"string" format:"date" example:"2025-01-15"`
	SupplierID     uuid.UUID       `json:"supplier_id"      swaggertype:"string" format:"uuid" example:"c7d3a5e1-2f4b-4a8c-b6d9-1e0f3a5b7c92"`
	ImageID        *uuid.UUID      `json:"image_id"         swaggertype:"string" format:"uuid" example:"e5b1f3a7-8c2d-4d6e-a9f0-3b7c1d5e9a24"`
}

func NewProductResponse(
	id uuid.UUID,
	name string,
	category string,
	price decimal.Decimal,
	availableStock int,
	lastUpdateDate Date,
	supplierID uuid.UUID,
	imageID *uuid.UUID,
) ProductResponse {
	return ProductResponse{
		Id:             id,
		Name:           name,
		Category:       category,
		Price:          price,
		AvailableStock: availableStock,
		LastUpdateDate: lastUpdateDate,
		SupplierID:     supplierID,
		ImageID:        imageID,
	}
}

type SaveProductResponse struct {
	Id uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"b2e4d6f8-1a3c-4b5d-8e7f-9a0c2e4d6f81"`
}

type DecreaseProductRequest struct {
	Quantity int `json:"quantity" minimum:"1" example:"2"`
}

func NewSaveProductResponse(id uuid.UUID) SaveProductResponse {
	return SaveProductResponse{Id: id}
}

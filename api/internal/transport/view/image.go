package view

import "github.com/google/uuid"

type SaveImageRequest struct {
	ProductId uuid.UUID `json:"product_id" swaggertype:"string" format:"uuid" example:"b2e4d6f8-1a3c-4b5d-8e7f-9a0c2e4d6f81"`
	Data      []byte    `json:"data"       swaggertype:"string" format:"byte" example:"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGNgYGD4DwABBAEAX+XDSwAAAABJRU5ErkJggg=="`
}

type SaveImageResponse struct {
	Id uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"e5b1f3a7-8c2d-4d6e-a9f0-3b7c1d5e9a24"`
}

type ChangeImageRequest struct {
	Data []byte `json:"data" swaggertype:"string" format:"byte" example:"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGNgYGD4DwABBAEAX+XDSwAAAABJRU5ErkJggg=="`
}

package view

import "github.com/google/uuid"

type SupplierRequest struct {
	Name        string  `json:"name"         example:"ООО Техноснаб"`
	PhoneNumber string  `json:"phone_number" example:"+79991234567"`
	Address     Address `json:"address"`
}

type SaveSupplierResponse struct {
	Id uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"c7d3a5e1-2f4b-4a8c-b6d9-1e0f3a5b7c92"`
}

func NewSaveSupplierResponse(id uuid.UUID) SaveSupplierResponse {
	return SaveSupplierResponse{id}
}

type SupplierResponse struct {
	Id          uuid.UUID  `json:"id"           swaggertype:"string" format:"uuid" example:"c7d3a5e1-2f4b-4a8c-b6d9-1e0f3a5b7c92"`
	Name        string     `json:"name"         example:"ООО Техноснаб"`
	PhoneNumber string     `json:"phone_number" example:"+79991234567"`
	Address_id  *uuid.UUID `json:"address_id"   swaggertype:"string" format:"uuid" example:"9a1c4e2d-1b7f-4c3a-8e5d-0f6a2b9c7d11"`
}

func NewSupplierResponse(
	id uuid.UUID,
	name string,
	addressID *uuid.UUID,
	phoneNumber string,
) SupplierResponse {
	return SupplierResponse{
		Id:          id,
		Name:        name,
		PhoneNumber: phoneNumber,
		Address_id:  addressID,
	}
}

package view

import (
	"github.com/google/uuid"
)

type ClientRequest struct {
	Name     string  `json:"client_name"     example:"Иван"`
	Surname  string  `json:"client_surname"  example:"Петров"`
	Birthday Date    `json:"birthday" swaggertype:"string" format:"date" example:"1990-05-17"`
	Gender   string  `json:"gender"   enums:"male,female" example:"male"`
	Address  Address `json:"address"`
}

type SaveClientResponse struct {
	Id uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"3f2b8c1e-6a4d-4e9b-9c1a-7d5e2f0a1b34"`
}

func NewSaveClientResponse(clientId uuid.UUID) SaveClientResponse {
	return SaveClientResponse{
		Id: clientId,
	}
}

type ClientResponse struct {
	Id               uuid.UUID  `json:"id"                swaggertype:"string" format:"uuid" example:"3f2b8c1e-6a4d-4e9b-9c1a-7d5e2f0a1b34"`
	Name             string     `json:"client_name  "              example:"Иван"`
	Surname          string     `json:"client_surname"           example:"Петров"`
	Birthday         Date       `json:"birthday"          swaggertype:"string" format:"date" example:"1990-05-17"`
	Gender           string     `json:"gender"            example:"male"`
	RegistrationDate Date       `json:"registration_date" swaggertype:"string" format:"date" example:"2025-01-15"`
	Address_id       *uuid.UUID `json:"address_id"        swaggertype:"string" format:"uuid" example:"9a1c4e2d-1b7f-4c3a-8e5d-0f6a2b9c7d11"`
}

func NewClientResponse(
	id uuid.UUID,
	name, surname, gender string,
	birthday, registrationDate Date,
	address_id *uuid.UUID,
) ClientResponse {
	return ClientResponse{
		Id:               id,
		Name:             name,
		Surname:          surname,
		Birthday:         birthday,
		Gender:           gender,
		RegistrationDate: registrationDate,
		Address_id:       address_id,
	}
}

type ChangeAddressRequest struct {
	Country string `json:"country" example:"Россия"`
	City    string `json:"city"    example:"Санкт-Петербург"`
	Street  string `json:"street"  example:"Невский пр., 10"`
}

type ChangeAddressResponse struct {
	AddressId uuid.UUID `json:"address_id" swaggertype:"string" format:"uuid" example:"9a1c4e2d-1b7f-4c3a-8e5d-0f6a2b9c7d11"`
}
